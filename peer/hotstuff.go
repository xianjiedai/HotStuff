package peer

import (
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)

var genesisBlock = types.NewBlock(types.Hash{}, types.QuorumCert{}, "", 0, 0)

// GetGenesis returns a pointer to the genesis block, the starting point for the hotstuff blockchain.
func GetGenesis() *types.Block {
	return genesisBlock
}

// Replica represents a remote replica participating in the consensus protocol.
type Replica struct {
	// ID returns the replica's id.
	ID types.ID
	// PublicKey returns the replica's public key.
	PublicKey types.PublicKey
	// Metadata returns the connection metadata sent by this replica.
	Metadata map[string]string
}

// Configuration holds information about the current configuration of replicas that participate in the protocol,
type HotstuffConfiguration struct {
	// ID of current Peer
	ID types.ID
	// Current Peer's Private Key
	PrivateKey types.PrivateKey
	// n >= 3f+1
	N int
	// QuorumSize returns the size of a quorum. (2f-1)
	Quorum int
	// Map of all replicas
	Replicas map[types.ID]Replica
	// If using 2 Chain instead of 3 Chain
	UseTwoChain bool


	// MODULES:
	// the leader protocol used 
	Leader modules.LeaderRotation
	// the crypto alogirthm used
	Crypto modules.Crypto
	// wrapper for the Blockchain storage
	BlockChain     modules.BlockChain
	// How to rotate the Leader
	LeaderRotation modules.LeaderRotation
	// Synchronization module
	Synchronizer   modules.Synchronizer
}

type Consensus interface {
	// StopVoting ensures that no voting happens in a view earlier than `view`.
	StopVoting(view types.View)
	// Propose starts a new proposal. The command is fetched from the command queue.
	Propose(cert types.SyncInfo)
	// CommittedBlock returns the most recently committed block.
	CommittedBlock() *types.Block
	// ChainLength returns the number of blocks that need to be chained together in order to commit.
	ChainLength() int
}
