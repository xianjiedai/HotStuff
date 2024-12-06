package peer

import (
	"sync"
	"time"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)

	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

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

// HSStore implements modules.BlockChain

type HSStore struct {
	sync.RWMutex
	chain map[types.Hash]*types.Block
	// Contains in value the timestamps of uncomitted block at point of chain entry.
	uncommittedBlocks map[types.Hash]time.Time
	// Contains in value duration for committed blocks between chain entry and block commit.
	committedBlocks map[types.Hash]time.Duration
}

func (store *HSStore) Store(block *types.Block) {
	store.Lock()
	defer store.Unlock()
	store.chain[block.Hash()] = block
	// Set time of storing. Will later be used to define commit latency.
	store.uncommittedBlocks[block.Hash()] = time.Now()
}

func (store *HSStore) Get(hash types.Hash) (*types.Block, bool) {
	store.RLock()
	defer store.RUnlock()
	block, ok := store.chain[hash]
	return block, ok
}

func (store *HSStore) Extends(block, target *types.Block) bool {
	current := block
	ok := true
	for ok && current.View() > target.View() {
		current, ok = store.Get(current.Parent())
	}
	return ok && current.Hash() == target.Hash()
}

func (store *HSStore) Commit(block *types.Block) error {
	store.Lock()
	defer store.Unlock()
	lastTime, ok := store.uncommittedBlocks[block.Hash()]
	if !ok {
		return xerrors.Errorf("Block to commit with hash %v is not yet in blockchain", block.Hash())
	}
	store.committedBlocks[block.Hash()] = time.Since(lastTime)
	return nil
}

var genesisBlock = types.NewBlock(types.Hash{}, types.QuorumCert{}, "", 0, 0)

// GetGenesis returns a pointer to the genesis block, the starting point for the hotstuff blockchain.
func GetGenesis() *types.Block {
	return genesisBlock
}

const LastBlockKey = "0000000000000000000000000000000000000000000000000000000000000000"
