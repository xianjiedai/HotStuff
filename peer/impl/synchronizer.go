// Package synchronizer implements the synchronizer module.
package impl

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

// Synchronizer synchronizes replicas to the same view.
type Synchronizer struct {
	blockChain     peer.BlockChain
	consensus      peer.Consensus
	crypto         modules.Crypto
	configuration  peer.HotstuffConfiguration
	leaderRotation modules.LeaderRotation
	logger         zerolog.Logger
	node 		   *node

	mut         sync.RWMutex // to protect the following
	currentView types.View
	highTC      types.TimeoutCert
	highQC      types.QuorumCert

	// A pointer to the last timeout message that we sent.
	// If a timeout happens again before we advance to the next view,
	// we will simply send this timeout again.
	lastTimeout *types.HSTimeoutMsg

	duration time.Duration
	timer    oneShotTimer

	// map of collected timeout messages per view
	timeouts map[types.View]map[types.ID]types.HSTimeoutMsg
}

// InitModule initializes the synchronizer.
func (s *Synchronizer) InitModule() {
	var err error
	s.highQC, err = s.crypto.CreateQuorumCert(peer.GetGenesis(), []types.PartialCert{})
	if err != nil {
		panic(fmt.Errorf("unable to create empty quorum cert for genesis block: %v", err))
	}
	s.highTC, err = s.crypto.CreateTimeoutCert(types.View(0), []types.HSTimeoutMsg{})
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

		timeouts: make(map[types.View]map[types.ID]types.HSTimeoutMsg),
	}
}

func (s *Synchronizer) Init(n any, blkChain peer.BlockChain, consensus peer.Consensus, leaderRotation modules.LeaderRotation){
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
func (s *Synchronizer) HighQC() types.QuorumCert {
	return s.highQC
}

// View returns the current view.
func (s *Synchronizer) View() types.View {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.currentView
}

// SyncInfo returns the highest known QC or TC.
func (s *Synchronizer) SyncInfo() types.SyncInfo {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return types.NewSyncInfo().WithQC(s.highQC).WithTC(s.highTC)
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
	timeoutMsg := types.HSTimeoutMsg{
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
func (s *Synchronizer) OnRemoteTimeout(timeout types.HSTimeoutMsg) error {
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
		timeouts = make(map[types.ID]types.HSTimeoutMsg)
		s.timeouts[timeout.View] = timeouts
	}

	if _, ok := timeouts[timeout.ID]; !ok {
		timeouts[timeout.ID] = timeout
	}

	if len(timeouts) < s.configuration.Quorum {
		return nil
	}

	// TODO: should probably change CreateTimeoutCert and maybe also CreateQuorumCert
	// to use maps instead of slices
	timeoutList := make([]types.HSTimeoutMsg, 0, len(timeouts))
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
func (s *Synchronizer) OnNewView(newView types.HSNewViewMsg) error {
	return s.AdvanceView(newView.SyncInfo)
}

// AdvanceView attempts to advance to the next view using the given QC.
// qc must be either a regular quorum certificate, or a timeout certificate.
func (s *Synchronizer) AdvanceView(syncInfo types.SyncInfo) error {
	v := types.View(0)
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
		qc     types.QuorumCert
		aggQC  types.AggregateQC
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
	s.logger.Debug().Msgf("I need to use this variable to get rid of the linter %d", timeout)
	// s.eventLoop.AddEvent(ViewChangeEvent{View: newView, Timeout: timeout})

	leader := s.leaderRotation.GetLeader(newView)
	if leader == s.configuration.ID {
		return s.consensus.Propose(syncInfo)
	} else {
		// TODO XI: Send new view to replica 
		syncMsg := types.HSNewViewMsg{ID: s.configuration.ID, SyncInfo: syncInfo}
		transpSync, err := s.node.conf.MessageRegistry.MarshalMessage(&syncMsg)
		if err != nil {
			return err
		}
		privMsg := types.PrivateMessage{
			Recipients: map[string]struct{}{string(leader): {}},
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
func (s *Synchronizer) updateHighQC(qc types.QuorumCert) error {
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
func (s *Synchronizer) updateHighTC(tc types.TimeoutCert) {
	if tc.View() > s.highTC.View() {
		s.highTC = tc
		s.logger.Debug().Msgf("HighTC updated")
	}
}

var _ modules.Synchronizer = (*Synchronizer)(nil)

// ViewChangeEvent is sent on the eventloop whenever a view change occurs.
type ViewChangeEvent struct {
	View    types.View
	Timeout bool
}

// TimeoutEvent is sent on the eventloop when a local timeout occurs.
type TimeoutEvent struct {
	View types.View
}
