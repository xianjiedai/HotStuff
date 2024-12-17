package impl

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"time"
)

// XJ: for test
// CreateTC: generate a TC for timeout msg
func (n *node) CreateTC(view hs.View, timeouts []hs.TimeoutMsg) (cert hs.TimeoutCert, err error) {
	return n.hotstuff.crypto.CreateTimeoutCert(view, timeouts)
}

// CreateQC: generate a QC for vote msg
func (n *node) CreateQC(block *hs.Block, signatures []hs.PartialCert) (cert hs.QuorumCert, err error) {
	return n.hotstuff.crypto.CreateQuorumCert(block, signatures)
}

// SignMsg: generate signature for any msg
func (n *node) SignMsg(message []byte) (signature hs.QuorumSignature, err error) {
	return n.hotstuff.crypto.Sign(message)
}

// TestAdvanceView: call synchronizer.AdvanceView
func (n *node) TestAdvanceView(syncInfo hs.SyncInfo) error {
	return n.HSAdvanceView(syncInfo)
}

func (n *node) GetSyncView() hs.View {
	return n.hotstuff.synchronizer.View()
}

func (n *node) GetSyncHighTC() hs.TimeoutCert {
	return n.hotstuff.synchronizer.HighTC()
}

func (n *node) GetSyncHighQC() hs.QuorumCert {
	return n.hotstuff.synchronizer.HighQC()
}

func (n *node) GetNextLeader(view hs.View) hs.ID {
	return n.hotstuff.leaderRotation.GetLeader(view)
}

func (n *node) GetHTID() hs.ID {
	return n.hotstuff.conf.ID
}

func (n *node) CreatePartialCert(block *hs.Block) (cert hs.PartialCert, err error) {
	return n.hotstuff.crypto.CreatePartialCert(block)
}

func (n *node) InsertBlock(block *hs.Block) {
	n.hotstuff.blockChain.Store(block)
}

func (n *node) StartSyncTimer() {
	// always nil
	err := n.SyncronizerStart()
	if err != nil {
		return
	}
}

func (n *node) GetHTStopVote() hs.View {
	return n.hotstuff.synchronizer.GetStopVoting()
}

func (n *node) CheckSyncTimeoutMap(v hs.View, id hs.ID) bool {
	_, ok := n.hotstuff.synchronizer.GetSyncTimeoutMap(v, id)
	return ok
}

func (s *Synchronizer) GetSyncTimeoutMap(v hs.View, id hs.ID) (hs.TimeoutMsg, bool) {
	s.mut.Lock()
	defer s.mut.Unlock()
	timeouts, ok := s.timeouts[v]
	if !ok {
		return hs.TimeoutMsg{}, false
	}
	dd, ok := timeouts[id]
	if !ok {
		return hs.TimeoutMsg{}, false
	}

	return dd, true
}

func (n *node) GetHSViewDuration() time.Duration {
	return n.conf.HotstuffConfiguration.ViewTimeout
}
