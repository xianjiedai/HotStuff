// Package synchronizer implements the synchronizer module.
package impl

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/rs/zerolog"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

// Synchronizer synchronizes replicas to the same view.
type Synchronizer struct {
	blockChain     hs.BlockChain
	consensus      hs.Consensus
	crypto         modules.Crypto
	configuration  hs.Configuration
	leaderRotation modules.LeaderRotation
	logger         zerolog.Logger
	node 		   *node

	mut         sync.RWMutex // to protect the following
	currentView hs.View
	highTC      hs.TimeoutCert
	highQC      hs.QuorumCert

	// A pointer to the last timeout message that we sent.
	// If a timeout happens again before we advance to the next view,
	// we will simply send this timeout again.
	lastTimeout *hs.TimeoutMsg

	duration time.Duration
	timer    oneShotTimer

	// map of collected timeout messages per view
	timeouts map[hs.View]map[hs.ID]hs.TimeoutMsg
}

// InitModule initializes the synchronizer.
func (s *Synchronizer) InitModule() {
	var err error
	s.highQC, err = s.crypto.CreateQuorumCert(hs.GetGenesis(), []hs.PartialCert{})
	if err != nil {
		panic(fmt.Errorf("unable to create empty quorum cert for genesis block: %v", err))
	}
	s.highTC, err = s.crypto.CreateTimeoutCert(hs.View(0), []hs.TimeoutMsg{})
	if err != nil {
		panic(fmt.Errorf("unable to create empty timeout cert for view 0: %v", err))
	}
}

// New creates a new Synchronizer.
func NewSync(viewDuration time.Duration) modules.Synchronizer {
	return &Synchronizer{
		currentView: 1,

		duration: viewDuration,
		timer:    oneShotTimer{time.AfterFunc(0, func() {})}, // dummy timer that will be replaced after start() is called

		timeouts: make(map[hs.View]map[hs.ID]hs.TimeoutMsg),
	}
}

func (s *Synchronizer) Init(n any, blkChain hs.BlockChain, consensus hs.Consensus, leaderRotation modules.LeaderRotation){
	s.node = n.(*node)
	s.logger = n.(*node).log;
	s.blockChain = blkChain
	s.consensus = consensus
	s.leaderRotation = leaderRotation
}

// A oneShotTimer is a timer that should not be reused.
type oneShotTimer struct {
	timerDoNotUse *time.Timer
}

func (t oneShotTimer) Stop() bool {
	return t.timerDoNotUse.Stop()
}

func (s *Synchronizer) startTimeoutTimer() {
	// Store the view in a local variable to avoid calling s.View() in the closure below,
	// thus avoiding a data race.
	// It is important that the timer is NOT reused because then the view would be wrong.
	s.timer = oneShotTimer{time.AfterFunc(s.duration, func() {
		// The event loop will execute onLocalTimeout for us.
		s.OnLocalTimeout()
		// s.eventLoop.AddEvent(TimeoutEvent{view})
	})}
}

func (s *Synchronizer) stopTimeoutTimer() {
	s.timer.Stop()
}

// Start starts the synchronizer with the given context.
func (s *Synchronizer) Start(ctx context.Context) error {
	s.startTimeoutTimer()

	go func() {
		<-ctx.Done()
		s.stopTimeoutTimer()
	}()

	// start the initial proposal
	if view := s.View(); view == 1 && s.leaderRotation.GetLeader(view) == s.configuration.ID {
		return s.consensus.Propose(s.SyncInfo())
	}
	return nil
}

// HighQC returns the highest known QC.
func (s *Synchronizer) HighQC() hs.QuorumCert {
	return s.highQC
}

// View returns the current view.
func (s *Synchronizer) View() hs.View {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.currentView
}

// SyncInfo returns the highest known QC or TC.
func (s *Synchronizer) SyncInfo() hs.SyncInfo {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return hs.NewSyncInfo().WithQC(s.highQC).WithTC(s.highTC)
}

// OnLocalTimeout is called when a local timeout happens.
func (s *Synchronizer) OnLocalTimeout() error {
	s.startTimeoutTimer()

	view := s.View()

	if s.lastTimeout != nil && s.lastTimeout.View == view {
		// TODO XI: Broadcast TimoutMSG to all peers
		// s.configuration.Timeout(*s.lastTimeout)
		return nil
	}

	s.logger.Debug().Msgf("OnLocalTimeout: %v", view)

	sig, err := s.crypto.Sign(view.ToBytes())
	if err != nil {
		s.logger.Warn().Msgf("Failed to sign view: %v", err)
		return xerrors.Errorf("Failed to sign view: %v", err)
	}
	timeoutMsg := hs.TimeoutMsg{
		ID:            s.configuration.ID,
		View:          view,
		SyncInfo:      s.SyncInfo(),
		ViewSignature: sig,
	}

	if s.configuration.UseTwoChain {
		// generate a second signature that will become part of the aggregateQC
		sig, err := s.crypto.Sign(timeoutMsg.ToBytes())
		if err != nil {
			s.logger.Warn().Msgf("Failed to sign timeout message: %v", err)
			return xerrors.Errorf("Failed to sign timeout message: %v", err)
		}
		timeoutMsg.MsgSignature = sig
	}
	s.lastTimeout = &timeoutMsg
	// stop voting for current view
	s.consensus.StopVoting(view)

	// TODO XI: Broadcast TimoutMSG to all peers
	// s.configuration.Timeout(timeoutMsg)
	return s.OnRemoteTimeout(timeoutMsg)
}

// OnRemoteTimeout handles an incoming timeout from a remote replica.
func (s *Synchronizer) OnRemoteTimeout(timeout hs.TimeoutMsg) error {
	currView := s.View()

	defer func() {
		// cleanup old timeouts
		for view := range s.timeouts {
			if view < currView {
				delete(s.timeouts, view)
			}
		}
	}()

	verifier := s.crypto
	if !verifier.Verify(timeout.ViewSignature, timeout.View.ToBytes()) {
		return xerrors.Errorf("Signature verification failed")
	}
	s.logger.Debug().Msgf("OnRemoteTimeout: %v", timeout)

	err := s.AdvanceView(timeout.SyncInfo)
	if err != nil {
		return err
	}

	timeouts, ok := s.timeouts[timeout.View]
	if !ok {
		timeouts = make(map[hs.ID]hs.TimeoutMsg)
		s.timeouts[timeout.View] = timeouts
	}

	if _, ok := timeouts[timeout.ID]; !ok {
		timeouts[timeout.ID] = timeout
	}

	if len(timeouts) < s.configuration.Quorum {
		return nil
	}

	timeoutList := make([]hs.TimeoutMsg, 0, len(timeouts))
	for _, t := range timeouts {
		timeoutList = append(timeoutList, t)
	}

	tc, err := s.crypto.CreateTimeoutCert(timeout.View, timeoutList)
	if err != nil {
		s.logger.Debug().Msgf("Failed to create timeout certificate: %v", err)
		return xerrors.Errorf("Failed to create timeout certificate: %v", err)
	}

	si := s.SyncInfo().WithTC(tc)

	if s.configuration.UseTwoChain {
		aggQC, err := s.crypto.CreateAggregateQC(currView, timeoutList)
		if err != nil {
			s.logger.Debug().Msgf("Failed to create aggregateQC: %v", err)
		} else {
			si = si.WithAggQC(aggQC)
		}
	}

	delete(s.timeouts, timeout.View)

	return s.AdvanceView(si)
}

// OnNewView handles an incoming consensus.NewViewMsg
func (s *Synchronizer) OnNewView(newView hs.NewViewMsg) error {
	return s.AdvanceView(newView.SyncInfo)
}

// AdvanceView attempts to advance to the next view using the given QC.
// qc must be either a regular quorum certificate, or a timeout certificate.
func (s *Synchronizer) AdvanceView(syncInfo hs.SyncInfo) error {
	v := hs.View(0)
	timeout := false

	// check for a TC
	if tc, ok := syncInfo.TC(); ok {
		if !s.crypto.VerifyTimeoutCert(tc) {
			s.logger.Info().Msgf("Timeout Certificate could not be verified!")
			return xerrors.Errorf("Timeout Certificate could not be verified!")
		}
		s.updateHighTC(tc)
		v = tc.View()
		timeout = true
	}

	var (
		haveQC bool
		qc     hs.QuorumCert
		aggQC  hs.AggregateQC
	)

	// check for an AggQC or QC
	if aggQC, haveQC = syncInfo.AggQC(); haveQC && s.configuration.UseTwoChain {
		highQC, ok := s.crypto.VerifyAggregateQC(aggQC)
		if !ok {
			s.logger.Info().Msgf("Aggregated Quorum Certificate could not be verified")
			return xerrors.Errorf("Aggregated Quorum Certificate could not be verified")
		}
		if aggQC.View() >= v {
			v = aggQC.View()
			timeout = true
		}
		// ensure that the true highQC is the one stored in the syncInfo
		syncInfo = syncInfo.WithQC(highQC)
		qc = highQC
	} else if qc, haveQC = syncInfo.QC(); haveQC {
		if !s.crypto.VerifyQuorumCert(qc) {
			s.logger.Info().Msgf("Quorum Certificate could not be verified!")
			return xerrors.Errorf("Quorum Certificate could not be verified!")
		}
	}

	if haveQC {
		err := s.updateHighQC(qc)
		if err != nil {
			return err
		}
		// if there is both a TC and a QC, we use the QC if its view is greater or equal to the TC.
		if qc.View() >= v {
			v = qc.View()
			timeout = false
		}
	}

	if v < s.View() {
		return nil
	}

	s.stopTimeoutTimer()

	newView := v + 1

	s.currentView = newView

	s.lastTimeout = nil

	s.startTimeoutTimer()

	s.logger.Debug().Msgf("advanced to view %d", newView)

	// TODO XI: start new View and timeout
	s.logger.Debug().Msgf("I need to use this variable to get rid of the linter %t", timeout)
	// s.eventLoop.AddEvent(ViewChangeEvent{View: newView, Timeout: timeout})

	leader := s.leaderRotation.GetLeader(newView)
	if leader == s.configuration.ID {
		return s.consensus.Propose(syncInfo)
	} else {
		syncMsg := hs.NewViewMsg{ID: s.configuration.ID, SyncInfo: syncInfo}
		transpSync, err := s.node.conf.MessageRegistry.MarshalMessage(&syncMsg)
		if err != nil {
			return err
		}
		privMsg := types.PrivateMessage{
			Recipients: map[string]struct{}{strconv.FormatUint(uint64(leader), 10): {}},
			Msg: &transpSync,
		}
		transpPriv, err := s.node.conf.MessageRegistry.MarshalMessage(&privMsg)
		if err != nil {
			return err
		}
		return s.node.Broadcast(transpPriv)
	}
}

// updateHighQC attempts to update the highQC, but does not verify the qc first.
// This method is meant to be used instead of the exported UpdateHighQC internally
// in this package when the qc has already been verified.
func (s *Synchronizer) updateHighQC(qc hs.QuorumCert) error {
	newBlock, ok := s.blockChain.Get(qc.BlockHash())
	if !ok {
		s.logger.Info().Msgf("updateHighQC: Could not find block referenced by new QC!")
		return xerrors.Errorf("updateHighQC: Could not find block referenced by new QC!")
	}

	if newBlock.View() > s.highQC.View() {
		s.highQC = qc
		s.logger.Debug().Msgf("HighQC updated")
	}
	return nil
}

// updateHighTC attempts to update the highTC, but does not verify the tc first.
func (s *Synchronizer) updateHighTC(tc hs.TimeoutCert) {
	if tc.View() > s.highTC.View() {
		s.highTC = tc
		s.logger.Debug().Msgf("HighTC updated")
	}
}

var _ modules.Synchronizer = (*Synchronizer)(nil)

// ViewChangeEvent is sent on the eventloop whenever a view change occurs.
type ViewChangeEvent struct {
	View    hs.View
	Timeout bool
}

// TimeoutEvent is sent on the eventloop when a local timeout occurs.
type TimeoutEvent struct {
	View hs.View
}
