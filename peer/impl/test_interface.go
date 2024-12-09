package impl

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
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
	//print(n.hotstuff.crypto)
	return n.hotstuff.crypto.Sign(message)
}

// TestAdvanceView: call synchronizer.AdvanceView
func (n *node) TestAdvanceView(syncInfo hs.SyncInfo) error {
	return n.hotstuff.synchronizer.AdvanceView(syncInfo)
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
