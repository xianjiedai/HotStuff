package modules

import (
	"context"

	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/types"
)

// Module interfaces

// LeaderRotation implements a leader rotation scheme.
type LeaderRotation interface {
	// GetLeader returns the id of the leader in the given view.
	GetLeader(types.View) types.ID
}

// Synchronizer synchronizes replicas to the same view.
type Synchronizer interface {
	// AdvanceView attempts to advance to the next view using the given QC.
	// qc must be either a regular quorum certificate, or a timeout certificate.
	AdvanceView(types.SyncInfo) error
	// View returns the current view.
	View() types.View
	// HighQC returns the highest known QC.
	HighQC() types.QuorumCert
	// HighTC returns the highest known TC.
	HighTC() types.TimeoutCert
	// Start starts the synchronizer with the given context.
	Start(context.Context) error
	// OnLocalTimeout is called when a local timeout happens.
	OnLocalTimeout(view types.View) error
	// OnRemoteTimeout handles an incoming timeout from a remote replica.
	OnRemoteTimeout(timeout types.HSTimeoutMsg) error
	// OnNewView handles an incoming consensus.NewViewMsg
	OnNewView(newView types.HSNewViewMsg) error

	// initialize with other modules
	Init(node any, blkChain peer.BlockChain, synchronizer peer.Consensus, leaderRotation LeaderRotation, crp Crypto)
}
