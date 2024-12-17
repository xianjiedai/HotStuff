// Package synchronizer implements the synchronizer module.
package impl

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/rs/zerolog"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
	"go.dedis.ch/cs438/peer/hotstuff/serde"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

// Synchronizer synchronizes replicas to the same view.
type Synchronizer struct {
	blockChain     hs.BlockChain
	voteBuffer     map[hs.View][]hs.VoteMsg
	crypto         modules.Crypto
	leaderRotation modules.LeaderRotation
	logger         *zerolog.Logger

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
	timeouts        map[hs.View]map[hs.ID]hs.TimeoutMsg
	runLocalTimeOut bool

	//	lastVote should be kept by hotstuff
	//but to prevent locks from intertwine with each other
	//we keep lastVote in sync
	lastVoteHS hs.View

	nodeStop bool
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
func NewSync(viewDuration time.Duration, log *zerolog.Logger) *Synchronizer {
	return &Synchronizer{
		currentView: 1,
		logger:      log,
		voteBuffer:  make(map[hs.View][]hs.VoteMsg),

		duration: viewDuration,
		timer:    oneShotTimer{time.AfterFunc(0, func() {})}, // dummy timer that will be replaced after start() is called

		timeouts: make(map[hs.View]map[hs.ID]hs.TimeoutMsg),

		lastVoteHS: 0,
		nodeStop:   false,
	}
}

func (s *Synchronizer) Init(blkChain hs.BlockChain, leaderRotation modules.LeaderRotation, crp modules.Crypto, log *zerolog.Logger) {
	s.logger = log
	s.blockChain = blkChain
	//s.consensus = consensus
	s.leaderRotation = leaderRotation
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

func (n *node) HSstartTimeoutTimer() {

	s := n.hotstuff.synchronizer
	if s.nodeStop {
		return
	}
	// Store the view in a local variable to avoid calling s.View() in the closure below,
	// thus avoiding a data race.
	view := s.currentView
	// It is important that the timer is NOT reused because then the view would be wrong.
	s.timer = oneShotTimer{time.AfterFunc(s.duration, func() {
		// The event loop will execute onLocalTimeout for us.
		err := n.HSOnLocalTimeout(view)
		if err != nil {
			n.log.Warn().Msgf("HT ID %v Local timeoutout call failed: %v", n.conf.HotstuffConfiguration.ID, err)
		}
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

func (s *Synchronizer) stopTimeoutTimerLock() {
	//s.mut.Lock()
	//defer s.mut.Unlock()
	s.timer.Stop()
}

// Start starts the synchronizer with the given context.
func (n *node) SyncronizerStart() error {
	s := n.hotstuff.synchronizer
	s.mut.Lock()
	defer s.mut.Unlock()
	n.HSstartTimeoutTimer()

	/*
		// use context to stop timer to prevent leakage
		go func() {
				<-ctx.Done()
				s.stopTimeoutTimer()
			}()
	*/

	// start the initial proposal
	if view := s.currentView; view == 1 && s.leaderRotation.GetLeader(view) == n.hotstuff.conf.ID {
		go func() {

			err := n.Propose(s.SyncInfo(), n.conf.HotstuffConfiguration.CarshProb)
			if err != nil {
				s.logger.Error().Msgf("HT ID %v is calling Start():"+
					"Failed to Propose at initial of synchronizer: %v", n.conf.HotstuffConfiguration.ID, err)
			}
		}()
	}
	return nil
}

// HighQC returns the highest known QC.
func (s *Synchronizer) HighQC() hs.QuorumCert {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.highQC
}

// HighTC returns the highest known TC.
func (s *Synchronizer) HighTC() hs.TimeoutCert {
	s.mut.RLock()
	defer s.mut.RUnlock()
	return s.highTC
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
	return s.syncInfoInner()
}

func (s *Synchronizer) syncInfoInner() hs.SyncInfo {
	return hs.NewSyncInfo().WithQC(s.highQC).WithTC(s.highTC)
}

// OnLocalTimeout is called when a local timeout happens.
// timer is stopped in the execution of OnRemoteTimeout
func (n *node) HSOnLocalTimeout(viewLocal hs.View) error {
	s := n.hotstuff.synchronizer

	// order of locks is always hotstuff then other modules to prevent deadlocks
	// need also hotstuff lock to change "stopVoting"
	//n.hotstuff.Lock()
	//defer n.hotstuff.Unlock()

	s.mut.Lock()
	defer s.mut.Unlock()

	// ignore when an old timer triggers timeout locally
	if viewLocal != s.currentView {
		s.logger.Debug().Msgf("HT ID %v is calling OnLocalTimeout(): rejecting %d "+
			"since current view (%d) is different", n.conf.HotstuffConfiguration.ID, viewLocal, s.View())
		return nil
	}

	// On local timeout: start next timer immediately
	s.logger.Debug().Msgf("HT ID %v is calling OnLocalTimeout: in view %v", n.conf.HotstuffConfiguration.ID, viewLocal)
	n.HSstartTimeoutTimer()
	view := s.currentView

	sig, err := s.crypto.Sign(view.ToBytes())
	if err != nil {
		s.logger.Warn().Msgf("HT ID %v Failed to sign view: %v", n.conf.HotstuffConfiguration.ID, err)
		return xerrors.Errorf("HT ID %v Failed to sign view: %v", n.conf.HotstuffConfiguration.ID, err)
	}
	timeoutMsg := hs.TimeoutMsg{
		ID:            n.hotstuff.conf.ID,
		View:          view,
		SyncInfo:      s.syncInfoInner(),
		ViewSignature: sig,
	}

	s.lastTimeout = &timeoutMsg

	// stop voting for current view
	s.stopVotingInternal(view)

	serdeToMsg, err := serde.SerializeTimeoutMsg(timeoutMsg)
	if err != nil {
		return err
	}
	transpTimeout, err := n.conf.MessageRegistry.MarshalMessage(&serdeToMsg)
	if err != nil {
		return err
	}
	go func() {
		err := n.Broadcast(transpTimeout)
		if err != nil {
			s.logger.Warn().Msgf("HT ID %v has Error in broadcasting timeout message: %v", n.conf.HotstuffConfiguration.ID, err)
		}
	}()
	//since broadcast will process the pkg locally, we can neglect
	//return n.HSOnRemoteTimeout(timeoutMsg)
	return nil
}

// OnRemoteTimeout handles an incoming timeout from a remote replica.
func (n *node) HSOnRemoteTimeout(timeout hs.TimeoutMsg) error {
	s := n.hotstuff.synchronizer
	s.mut.Lock()
	defer s.mut.Unlock()

	for view := range s.timeouts {
		if view < s.currentView {
			delete(s.timeouts, view)
		}
	}

	//s.logger.Debug().Msgf("node ", s.configuration.ID, ": receiving remote timeout from node", timeout.ID)

	verifier := s.crypto
	if !verifier.Verify(timeout.ViewSignature, timeout.View.ToBytes()) {
		return xerrors.Errorf("Signature verification failed")
	}
	s.logger.Debug().Msgf("HT ID %v is in OnRemoteTimeout: %v", n.hotstuff.conf.ID, timeout)

	/*
		A. timeout from myself:
				1. trivial update of TC & QC;
				2. only timer is reset and currView is increased;
				3. send new view to the next leader
		B. timeout from others with (not older) TC or QC: same but update TC & QC
		C. timeout from others with older TC or QC: ignore
	*/
	err := n.hsAdvanceViewInner(timeout.SyncInfo)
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

	if len(timeouts) < n.hotstuff.conf.Quorum {
		return nil
	}

	// timeoutList: deep copy of s.timeouts[timeout.View]
	timeoutList := make([]hs.TimeoutMsg, 0, len(timeouts))
	for _, t := range timeouts {
		timeoutList = append(timeoutList, t)
	}

	tc, err := s.crypto.CreateTimeoutCert(timeout.View, timeoutList)
	if err != nil {
		s.logger.Debug().Msgf("HT ID %v is calling CreateTimeoutCert(): "+
			"Failed to create TimeoutCert: %v", n.conf.HotstuffConfiguration.ID, err)
		return xerrors.Errorf("HT ID %v is calling CreateTimeoutCert(): "+
			"Failed to create TimeoutCert: %v", n.conf.HotstuffConfiguration.ID, err)
	}

	si := s.syncInfoInner().WithTC(tc)

	delete(s.timeouts, timeout.View)

	// to update TC only when a new TC can be formed
	return n.hsAdvanceViewInner(si)
}

// OnNewView handles an incoming consensus.NewViewMsg
func (n *node) HSOnNewView(newView hs.NewViewMsg) error {
	return n.HSAdvanceView(newView.SyncInfo)
}

// AdvanceView attempts to advance to the next view using the given QC.
// qc must be either a regular quorum certificate, or a timeout certificate.
func (n *node) HSAdvanceView(syncInfo hs.SyncInfo) error {
	s := n.hotstuff.synchronizer
	// s.logger.Debug().Msgf("HT ID %v is calling HSAdvanceView(): %v", n.conf.HotstuffConfiguration.ID, syncInfo)
	s.mut.Lock()
	defer s.mut.Unlock()
	return n.hsAdvanceViewInner(syncInfo)
}

func (n *node) hsAdvanceViewInner(syncInfo hs.SyncInfo) error {
	s := n.hotstuff.synchronizer
	// v: dummy buffer for the view number of syncInfo
	v := hs.View(0)

	// check for a TC
	if tc, ok := syncInfo.TC(); ok {
		if !s.crypto.VerifyTimeoutCert(tc) {
			s.logger.Info().Msgf("HT ID %v is calling VerifyTimeoutCert(): "+
				"could not be verified", n.conf.HotstuffConfiguration.ID)
			return xerrors.Errorf("HT ID %v is calling VerifyTimeoutCert(): "+
				"could not be verified", n.conf.HotstuffConfiguration.ID)
		}
		s.updateHighTCInner(tc)
		v = tc.View()
	}

	var (
		haveQC bool
		qc     hs.QuorumCert
	)

	// check for an AggQC or QC
	if qc, haveQC = syncInfo.QC(); haveQC {
		if !s.crypto.VerifyQuorumCert(qc) {
			s.logger.Info().Msgf("HT ID %v is calling VerifyQuorumCert(): "+
				"could not be verified", n.conf.HotstuffConfiguration.ID)
			return xerrors.Errorf("HT ID %v is calling VerifyQuorumCert(): "+
				"could not be verified", n.conf.HotstuffConfiguration.ID)
		}
	}

	if haveQC {
		err := s.updateHighQCInner(qc)
		if err != nil {
			return err
		}
		// s.logger.Debug().Msgf("HT ID %v: HighQC updated", n.conf.HotstuffConfiguration.ID)

		// if there is both a TC and a QC, we use the QC if its view is greater or equal to the TC.
		if qc.View() >= v {
			v = qc.View()
		}
	}

	// timeout from myself will pass
	//(return & stop at here)
	if v < s.currentView {
		return nil
	}

	// move to next view
	s.stopTimeoutTimer()

	newView := v + 1

	s.currentView = newView
	s.lastTimeout = nil

	n.HSstartTimeoutTimer()

	//s.logger.Debug().Msgf("HT ID %v has advanced to view %d", n.hotstuff.conf.ID, newView)

	leader := s.leaderRotation.GetLeader(newView)
	if leader == n.hotstuff.conf.ID {
		//s.logger.Debug().Msgf("HT ID %v is waiting for proposing lock", n.hotstuff.conf.ID)
		go func() {
			err := n.Propose(s.SyncInfo(), n.conf.HotstuffConfiguration.CarshProb)
			if err != nil {
				s.logger.Warn().Msgf("HT ID %v is calling Propose: Error in broadcasting Propose message: %v", n.conf.HotstuffConfiguration.ID, err)
			}
		}()
		return nil
	} else {
		syncMsg := hs.NewViewMsg{ID: n.hotstuff.conf.ID, SyncInfo: syncInfo}
		serdeNewViewMsg, err := serde.SerializeNewViewMsg(syncMsg)
		if err != nil {
			return err
		}
		transpSync, err := n.conf.MessageRegistry.MarshalMessage(&serdeNewViewMsg)
		if err != nil {
			return err
		}
		privMsg := types.PrivateMessage{
			Recipients: map[string]struct{}{
				strconv.FormatUint(uint64(leader), 10): {},
			},
			Msg: &transpSync,
		}
		transpPriv, err := n.conf.MessageRegistry.MarshalMessage(&privMsg)
		if err != nil {
			s.logger.Error().Msgf("HT ID %v: Error in broadcasting private NewViewMsg message: %v", n.conf.HotstuffConfiguration.ID, err)
			return err
		}
		go func() {
			err := n.Broadcast(transpPriv)
			if err != nil {
				s.logger.Warn().Msgf("HT ID %v: Error in broadcasting timeout message: %v", n.conf.HotstuffConfiguration.ID, err)
			}
		}()
		return nil
	}
}

// updateHighQCInner attempts to update the highQC, but does not verify the qc first.
// This method is meant to be used instead of the exported UpdateHighQC internally
// in this package when the qc has already been verified.
func (s *Synchronizer) updateHighQCInner(qc hs.QuorumCert) error {
	newBlock, ok := s.blockChain.LocalGet(qc.BlockHash())
	if !ok {
		s.logger.Info().Msgf("updateHighQC: Could not find block referenced by new QC!")
		return xerrors.Errorf("updateHighQC: Could not find block referenced by new QC!")
	}

	if newBlock.View() > s.highQC.View() {
		s.logger.Debug().Msgf("HighQC updated")
		s.highQC = qc
	}
	return nil
}

// updateHighTCInner attempts to update the highTC, but does not verify the tc first.
func (s *Synchronizer) updateHighTCInner(tc hs.TimeoutCert) {
	if tc.View() > s.highTC.View() {
		s.highTC = tc
		s.logger.Debug().Msgf("HighTC updated")
	}
}

func (s *Synchronizer) GetAndDeleteReorderedVoteMsgs(view hs.View) []hs.VoteMsg {
	s.mut.Lock()
	defer s.mut.Unlock()

	voteMsgs := s.voteBuffer[view]
	delete(s.voteBuffer, view)
	return voteMsgs
}

// getStopVoting ensures that no voting happens in a view earlier than `view`.
func (s *Synchronizer) GetStopVoting() hs.View {
	s.mut.Lock()
	defer s.mut.Unlock()
	return s.lastVoteHS
}

func (s *Synchronizer) StopVoting(view hs.View) {
	s.mut.Lock()
	defer s.mut.Unlock()
	s.stopVotingInternal(view)
}
func (s *Synchronizer) stopVotingInternal(view hs.View) {
	if s.lastVoteHS < view {
		s.lastVoteHS = view
	}
}
