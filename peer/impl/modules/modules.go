package modules

import (
	"context"

	"go.dedis.ch/cs438/types"
)

// Module interfaces

// BlockChain is a datastructure that stores a chain of blocks.
// It is not required that a block is stored forever,
// but a block must be stored until at least one of its children have been committed.
type BlockChain interface {
	// Store stores a block in the blockchain.
	Store(*types.Block)

	// Get retrieves a block given its hash, attempting to fetching it from other replicas if necessary.
	Get(types.Hash) (*types.Block, bool)

	// Extends checks if the given block extends the branch of the target hash.
	Extends(block, target *types.Block) bool

	// Commit adds the block hash to the committed blocks list.
	Commit(block *types.Block) error
}


// LeaderRotation implements a leader rotation scheme.
type LeaderRotation interface {
	// GetLeader returns the id of the leader in the given view.
	GetLeader(types.View) types.ID
}


// Synchronizer synchronizes replicas to the same view.
type Synchronizer interface {
	// AdvanceView attempts to advance to the next view using the given QC.
	// qc must be either a regular quorum certificate, or a timeout certificate.
	AdvanceView(types.SyncInfo)
	// View returns the current view.
	View() types.View
	// HighQC returns the highest known QC.
	HighQC() types.QuorumCert
	// Start starts the synchronizer with the given context.
	Start(context.Context)
	// OnLocalTimeout is called when a local timeout happens.
	OnLocalTimeout()
	// OnRemoteTimeout handles an incoming timeout from a remote replica.
	OnRemoteTimeout(timeout types.HSTimeoutMsg)
	// OnNewView handles an incoming consensus.NewViewMsg
	OnNewView(newView types.HSNewViewMsg)
}
