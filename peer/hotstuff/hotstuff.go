package hotstuff

import (
	"sync"
	"time"

	"golang.org/x/xerrors"
)

// BlockChain is a datastructure that stores a chain of blocks.
// It is not required that a block is stored forever,
// but a block must be stored until at least one of its children have been committed.
type BlockChain interface {
	// Store stores a block in the blockchain.
	Store(*Block)

	// Searches locally for a block
	LocalGet(Hash) (*Block, bool)

	// get block (also from the network if needed)
	// Get(Hash) (*Block, bool)

	// Extends checks if the given block extends the branch of the target hash.
	Extends(block, target *Block) bool

	// Commit adds the block hash to the committed blocks list.
	Commit(block *Block) error

	GetBlockChain() map[Hash]*Block
	GetCommittedBlocks() []Block
	GetMeanLatency() time.Duration
	GetAllLatencies() (map[Hash]time.Time, map[Hash]time.Duration)
}

type HotstuffConsensus interface {
	SetHSCommand(Command)

	// Get retrieves a block given its hash locally.
	LocalGet(Hash) (*Block, bool)

	// Get retrieves a block given its hash, attempting to fetching it from other replicas if necessary.
	GetBlock(Hash) (*Block, bool)

	// Extends checks if the given block extends the branch of the target hash.
	Extends(block, target *Block) bool

	GetBlockChain() map[Hash]*Block
	GetCommittedBlocks() []Block
	GetMeanLatency() time.Duration
	GetAllLatencies() (map[Hash]time.Time, map[Hash]time.Duration)
}

// Replica represents a remote replica participating in the consensus protocol.
type Replica struct {
	// ID returns the replica's id.
	ID ID
	// PublicKey returns the replica's public key.
	PublicKey PublicKey
	// Metadata returns the connection metadata sent by this replica.
	Metadata map[string]string
}

// Configuration holds information about the current configuration of replicas that participate in the protocol,
type Configuration struct {
	// ID of current Peer
	ID ID
	// Current Peer's Private Key
	PrivateKey PrivateKey
	// n >= 3f+1
	N int
	// QuorumSize returns the size of a quorum. (2f-1)
	Quorum int
	// Map of all replicas
	Replicas map[ID]Replica
	// If using 2 Chain instead of 3 Chain
	UseTwoChain bool

	// Network Delay (must be shorter than view Timeout)
	NetworkDelay time.Duration
	// View Timeout
	ViewTimeout time.Duration

	// if MaxMessages = 0 -> run infinitely -> else we only propose MaxMessages total messages
	MaxMessages int


	// When proposing try forking -> simulate Byzantine behaviour
	TryFork bool

	// When proposing ingore -> simulate Byzantine behaviour
	KeepQuiet bool
}

// ----------------------------------------- BLOCKCHAIN ---------------------------------------------------

var genesisBlock = NewBlock(Hash{}, QuorumCert{}, "", 0, 0)

// GetGenesis returns a pointer to the genesis block, the starting point for the hotstuff blockchain.
func GetGenesis() *Block {
	return genesisBlock
}

const LastBlockKey = "0000000000000000000000000000000000000000000000000000000000000000"

// HSStore implements peer.BlockChain

type Store struct {
	sync.RWMutex
	conf         Configuration
	lastCommited *Block
	chain        map[Hash]*Block
	// Contains in value the timestamps of uncomitted block at point of chain entry.
	uncommittedBlocks map[Hash]time.Time
	// Contains in value duration for committed blocks between chain entry and block commit.
	committedBlocks map[Hash]time.Duration
}

func NewHSStore(conf Configuration) BlockChain {
	return &Store{
		conf:              conf,
		lastCommited:      nil,
		chain:             make(map[Hash]*Block),
		uncommittedBlocks: make(map[Hash]time.Time),
		committedBlocks:   make(map[Hash]time.Duration),
	}
}

func (store *Store) Store(block *Block) {
	store.Lock()
	defer store.Unlock()
	store.chain[block.Hash()] = block
	// Set time of storing. Will later be used to define commit latency.
	store.uncommittedBlocks[block.Hash()] = time.Now()
}

func (store *Store) LocalGet(hash Hash) (*Block, bool) {
	store.RLock()
	defer store.RUnlock()
	block, ok := store.chain[hash]
	return block, ok
}

func (store *Store) Extends(block, target *Block) bool {
	current := block
	ok := true
	for ok && current.View() > target.View() {
		current, ok = store.LocalGet(current.Parent())
	}
	return ok && current.Hash() == target.Hash()
}

func (store *Store) Commit(block *Block) error {
	store.Lock()
	defer store.Unlock()
	if block.Hash() == GetGenesis().Hash() {
		return nil
	}
	lastTime, ok := store.uncommittedBlocks[block.Hash()]
	if !ok {
		return xerrors.Errorf("Block to commit with hash %v is not yet in blockchain", block.Hash())
	}
	store.committedBlocks[block.Hash()] = time.Since(lastTime)
	store.lastCommited = block
	return nil
}

func (store *Store) GetBlockChain() map[Hash]*Block {
	store.Lock()
	defer store.Unlock()

	clone := make(map[Hash]*Block)
	for key, val := range store.chain {
		clone[key] = val
	}

	return clone
}

func (store *Store) GetCommittedBlocks() []Block {
	store.Lock()
	defer store.Unlock()

	committedBlocks := make([]Block, len(store.committedBlocks))
	currentBlock := store.lastCommited
	for ind := len(store.committedBlocks) - 1; ind >= 0 && currentBlock.hash != GetGenesis().Hash(); ind-- {
		committedBlocks[ind] = *currentBlock
		currentBlock = store.chain[currentBlock.QuorumCert().hash]
	}

	return committedBlocks
}

func (store *Store) GetMeanLatency() time.Duration {
	store.Lock()
	defer store.Unlock()

	if len(store.committedBlocks) == 0 {
		return 0
	}

	var meanDuration time.Duration
	for _, duration := range store.committedBlocks {
		meanDuration += duration
	}
	return meanDuration / time.Duration(len(store.committedBlocks))
}


func (store *Store) GetAllLatencies() (map[Hash]time.Time, map[Hash]time.Duration) {
	store.Lock()
	defer store.Unlock()

	startTime := make(map[Hash]time.Time)
	durationTime := make(map[Hash]time.Duration)
	for key, val := range store.uncommittedBlocks {
		startTime[key] = val
	}

	for key, val := range store.committedBlocks {
		durationTime[key] = val
	}

	return startTime, durationTime
}