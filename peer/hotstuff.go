package peer

import (
	"time"

	"go.dedis.ch/cs438/types"
)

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

type HotstuffConsensus interface {
	SetHSCommand(types.Command)

	// Get retrieves a block given its hash, attempting to fetching it from other replicas if necessary.
	Get(types.Hash) (*types.Block, bool)

	// Extends checks if the given block extends the branch of the target hash.
	Extends(block, target *types.Block) bool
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

	// Network Delay (must be shorter than view Timeout)
	NetworkDelay time.Duration
	// View Timeout
	ViewTimeout time.Duration

}

type Consensus interface {
	// StopVoting ensures that no voting happens in a view earlier than `view`.
	StopVoting(view types.View) 
	// Propose starts a new proposal. The command is fetched from the command queue.
	Propose(cert types.SyncInfo) error
	// CommittedBlock returns the most recently committed block.
	CommittedBlock() *types.Block
	// ChainLength returns the number of blocks that need to be chained together in order to commit.
	ChainLength() int
}


var genesisBlock = types.NewBlock(types.Hash{}, types.QuorumCert{}, "", 0, 0)

// GetGenesis returns a pointer to the genesis block, the starting point for the hotstuff blockchain.
func GetGenesis() *types.Block {
	return genesisBlock
}

const LastBlockKey = "0000000000000000000000000000000000000000000000000000000000000000"
