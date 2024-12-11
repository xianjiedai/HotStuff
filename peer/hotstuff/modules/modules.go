package modules

import (
	"context"

	hs "go.dedis.ch/cs438/peer/hotstuff"
)

// Module interfaces

// LeaderRotation implements a leader rotation scheme.
type LeaderRotation interface {
	// GetLeader returns the id of the leader in the given view.
	GetLeader(hs.View) hs.ID
}

// Synchronizer synchronizes replicas to the same view.
type Synchronizer interface {
	// AdvanceView attempts to advance to the next view using the given QC.
	// qc must be either a regular quorum certificate, or a timeout certificate.
	AdvanceView(hs.SyncInfo) error
	// View returns the current view.
	View() hs.View
	// HighQC returns the highest known QC.
	HighQC() hs.QuorumCert
	// HighTC returns the highest known TC.
	HighTC() hs.TimeoutCert
	// Start starts the synchronizer with the given context.
	Start(context.Context) error
	// OnLocalTimeout is called when a local timeout happens.
	OnLocalTimeout(view hs.View) error
	// OnRemoteTimeout handles an incoming timeout from a remote replica.
	OnRemoteTimeout(timeout hs.TimeoutMsg) error
	// OnNewView handles an incoming consensus.NewViewMsg
	OnNewView(newView hs.NewViewMsg) error

	// initialize with other modules
	Init(blkChain hs.BlockChain, leaderRotation LeaderRotation, crp Crypto)
	// for test only
	StartTimeoutTimer()
	GetSyncTimeoutMap(v hs.View, id hs.ID) (hs.TimeoutMsg, bool)
}
