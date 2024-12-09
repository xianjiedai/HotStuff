// Package synchronizer implements the synchronizer module.
package impl

import "C"
import (
	"context"
	"fmt"
	"strconv"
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
	blockChain peer.BlockChain
	// TODO XJ: use pointer of peer.Consensus ?
	consensus      peer.Consensus
	crypto         modules.Crypto
	configuration  peer.HotstuffConfiguration
	leaderRotation modules.LeaderRotation
	logger         zerolog.Logger
	node           *node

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

	// XJ: data race?
	//runLocalTimeOut is to prevent from calling onLocalTimeout again while onLocalTimeout is running
	runLocalTimeOut bool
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

func (s *Synchronizer) Init(n any, blkChain peer.BlockChain, consensus peer.Consensus, leaderRotation modules.LeaderRotation, crp modules.Crypto) {
	s.node = n.(*node)
	s.logger = n.(*node).log
	s.blockChain = blkChain
	s.consensus = consensus
	s.leaderRotation = leaderRotation
	// TODO XJ: double-check when to call InitModule()
	s.crypto = crp
	s.InitModule()

	//XJ: data race?
	s.runLocalTimeOut = false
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
	view := s.View()
	// It is important that the timer is NOT reused because then the view would be wrong.
	s.timer = oneShotTimer{time.AfterFunc(s.duration, func() {
		// The event loop will execute onLocalTimeout for us.
		s.OnLocalTimeout(view)
		// s.eventLoop.AddEvent(TimeoutEvent{view})
	})}
}

// stopTimeoutTimer：stop the timer; safe to call after or during s.OnLocalTimeout(view)
// since it's being executed in another goroutine;
// very rare case is that
// at the moment of timeout, OnLocalTimeout() is supposed to be called
// but stopTimeoutTimer() is also called so OnLocalTimeout() wont be executed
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
	// XJ: data race?
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.highQC
}

// HighTC returns the highest known TC.
func (s *Synchronizer) HighTC() types.TimeoutCert {
	// XJ: data race?
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.highTC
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
// timer is stopped in the execution of OnRemoteTimeout
func (s *Synchronizer) OnLocalTimeout(viewLocal types.View) error {
	// ignore when an old timer triggers timeout locally
	if viewLocal != s.View() {
		s.logger.Debug().Msgf("OnLocalTimeout(): rejecting %d "+
			"since current view (%d) is different", viewLocal, s.View())
		return nil
	}

	// XJ: data race?
	s.mut.Lock()
	if s.runLocalTimeOut {
		s.mut.Unlock()
		s.logger.Error().Msgf("Calling OnLocalTimeout again while OnLocalTimeout is running")
		return xerrors.Errorf("Calling OnLocalTimeout again while OnLocalTimeout is running")
	}
	s.runLocalTimeOut = true
	s.mut.Unlock()

	defer func() {
		s.mut.Lock()
		s.runLocalTimeOut = false
		s.mut.Unlock()
	}()

	// On local timeout: start next timer immediately
	s.startTimeoutTimer()
	view := s.View()

	// XJ: data race?
	s.mut.Lock()
	lastTO := s.lastTimeout
	if lastTO != nil && lastTO.View == view {
		// (Done) TODO XI: Broadcast TimoutMSG to all peers
		transpTimeout, err := s.node.conf.MessageRegistry.MarshalMessage(lastTO)
		s.mut.Unlock()
		if err != nil {
			return err
		}
		go func() {
			err := s.node.Broadcast(transpTimeout)
			if err != nil {
				s.logger.Warn().Msgf("Error in broadcasting timeout message: %v", err)
			}
		}()
		return nil
	} else {
		s.mut.Unlock()

	}

	s.logger.Debug().Msgf("OnLocalTimeout: %v", view)

	sig, err := s.crypto.Sign(view.ToBytes())
	if err != nil {
		s.logger.Warn().Msgf("Failed to sign view: %v", err)
		return xerrors.Errorf("Failed to sign view: %v", err)
	}
	// generate timeout msg without TC & QC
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

	// XJ: data race?
	s.mut.Lock()
	s.lastTimeout = &timeoutMsg
	s.mut.Unlock()

	// stop voting for current view
	s.consensus.StopVoting(view)

	// TODO XI: Broadcast TimoutMSG to all peers
	transpTimeout, err := s.node.conf.MessageRegistry.MarshalMessage(&timeoutMsg)
	if err != nil {
		return err
	}
	go func() {
		err := s.node.Broadcast(transpTimeout)
		if err != nil {
			s.logger.Warn().Msgf("Error in broadcasting timeout message: %v", err)
		}
	}()
	return s.OnRemoteTimeout(timeoutMsg)
}

// OnRemoteTimeout handles an incoming timeout from a remote replica.
func (s *Synchronizer) OnRemoteTimeout(timeout types.HSTimeoutMsg) error {
	currView := s.View()

	defer func() {
		// cleanup old timeouts
		// XJ: data race?
		s.mut.Lock()
		for view := range s.timeouts {
			if view < currView {
				delete(s.timeouts, view)
			}
		}
		s.mut.Unlock()
	}()

	verifier := s.crypto
	if !verifier.Verify(timeout.ViewSignature, timeout.View.ToBytes()) {
		return xerrors.Errorf("Signature verification failed")
	}
	s.logger.Debug().Msgf("OnRemoteTimeout: %v", timeout)

	/*
		A. timeout from myself:
				1. trivial update of TC & QC;
				2. only timer is reset and currView is increased;
				3. send new view to the next leader
		B. timeout from others with (not older) TC or QC: same but update TC & QC
		C. timeout from others with older TC or QC: ignore
	*/
	err := s.AdvanceView(timeout.SyncInfo)
	if err != nil {
		return err
	}

	// XJ: data race?
	s.mut.Lock()
	timeouts, ok := s.timeouts[timeout.View]
	if !ok {
		timeouts = make(map[types.ID]types.HSTimeoutMsg)
		s.timeouts[timeout.View] = timeouts
	}

	if _, ok := timeouts[timeout.ID]; !ok {
		timeouts[timeout.ID] = timeout
	}

	if len(timeouts) < s.configuration.Quorum {
		// XJ: data race?
		s.mut.Unlock()
		return nil
	}

	// timeoutList: deep copy of s.timeouts[timeout.View]
	timeoutList := make([]types.HSTimeoutMsg, 0, len(timeouts))
	for _, t := range timeouts {
		timeoutList = append(timeoutList, t)
	}
	// XJ: data race?
	s.mut.Unlock()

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

	// XJ: data race?
	s.mut.Lock()
	delete(s.timeouts, timeout.View)
	s.mut.Unlock()

	// to update TC only when a new TC can be formed
	return s.AdvanceView(si)
}

// OnNewView handles an incoming consensus.NewViewMsg
func (s *Synchronizer) OnNewView(newView types.HSNewViewMsg) error {
	return s.AdvanceView(newView.SyncInfo)
}

// AdvanceView attempts to advance to the next view using the given QC.
// qc must be either a regular quorum certificate, or a timeout certificate.
func (s *Synchronizer) AdvanceView(syncInfo types.SyncInfo) error {
	// v: dummy buffer for the view number of syncInfo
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

	// timeout from myself will pass
	if v < s.View() {
		return nil
	}

	// move to next view
	s.stopTimeoutTimer()

	newView := v + 1

	// XJ: data race?
	s.mut.Lock()
	s.currentView = newView
	s.lastTimeout = nil
	s.mut.Unlock()

	s.startTimeoutTimer()

	s.logger.Debug().Msgf("advanced to view %d", newView)

	// (Done)TODO XI: start new View and timeout
	s.logger.Debug().Msgf("I need to use this variable to get rid of the linter %t", timeout)
	// ViewChangeEvent is used to calculate metric: numView++; numTimeout ++ if timeout
	// s.eventLoop.AddEvent(ViewChangeEvent{View: newView, Timeout: timeout})

	leader := s.leaderRotation.GetLeader(newView)
	if leader == s.configuration.ID {
		return s.consensus.Propose(syncInfo)
	} else {
		syncMsg := types.HSNewViewMsg{ID: s.configuration.ID, SyncInfo: syncInfo}
		transpSync, err := s.node.conf.MessageRegistry.MarshalMessage(&syncMsg)
		if err != nil {
			return err
		}
		privMsg := types.PrivateMessage{
			Recipients: map[string]struct{}{
				strconv.FormatUint(uint64(leader), 10): {},
			},
			Msg: &transpSync,
		}
		transpPriv, err := s.node.conf.MessageRegistry.MarshalMessage(&privMsg)
		if err != nil {
			return err
		}
		go func() {
			err := s.node.Broadcast(transpPriv)
			if err != nil {
				s.logger.Warn().Msgf("Error in broadcasting timeout message: %v", err)
			}
		}()
		return nil
		//return s.node.Broadcast(transpPriv)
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

	// XJ: data race?
	s.mut.Lock()
	defer s.mut.Unlock()
	if newBlock.View() > s.highQC.View() {
		s.highQC = qc
		s.logger.Debug().Msgf("HighQC updated")
	}
	return nil
}

// updateHighTC attempts to update the highTC, but does not verify the tc first.
func (s *Synchronizer) updateHighTC(tc types.TimeoutCert) {
	// XJ: data race?
	s.mut.Lock()
	defer s.mut.Unlock()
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
