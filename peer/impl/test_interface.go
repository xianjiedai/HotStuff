package impl

import "go.dedis.ch/cs438/types"

// XJ: for test
// CreateTC: generate a TC for timeout msg
func (n *node) CreateTC(view types.View, timeouts []types.HSTimeoutMsg) (cert types.TimeoutCert, err error) {
	return n.hotstuff.crypto.CreateTimeoutCert(view, timeouts)
}

// CreateQC: generate a QC for vote msg
func (n *node) CreateQC(block *types.Block, signatures []types.PartialCert) (cert types.QuorumCert, err error) {
	return n.hotstuff.crypto.CreateQuorumCert(block, signatures)
}

// SignMsg: generate signature for any msg
func (n *node) SignMsg(message []byte) (signature types.QuorumSignature, err error) {
	//print(n.hotstuff.crypto)
	return n.hotstuff.crypto.Sign(message)
}

// TestAdvanceView: call synchronizer.AdvanceView
func (n *node) TestAdvanceView(syncInfo types.SyncInfo) error {
	return n.hotstuff.synchronizer.AdvanceView(syncInfo)
}

func (n *node) GetSyncView() types.View {
	return n.hotstuff.synchronizer.View()
}

func (n *node) GetSyncHighTC() types.TimeoutCert {
	return n.hotstuff.synchronizer.HighTC()
}

func (n *node) GetSyncHighQC() types.QuorumCert {
	return n.hotstuff.synchronizer.HighQC()
}

func (n *node) GetNextLeader(view types.View) types.ID {
	return n.hotstuff.leaderRotation.GetLeader(view)
}
