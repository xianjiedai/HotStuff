package impl

import (
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/crypto"
	"go.dedis.ch/cs438/peer/impl/crypto/bls12"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)


type Hotstuff struct {
	node *node
	
	impl Rules
	
	conf 		   peer.HotstuffConfiguration
	blockChain     peer.BlockChain
	
	crypto         modules.Crypto
	leaderRotation modules.LeaderRotation
	synchronizer   modules.Synchronizer
	
	
	sync.Mutex
	waitingCommands map[types.Command]struct{}
	lastVote types.View

	bExec *types.Block
	verifiedVotes map[types.Hash][]types.PartialCert // verified votes that could become a QC
}


// ------------------------ PUBLIC INTERFACE -------------------------------------------
func (n *node) GetHSCommand(cmd types.Command){
	n.hotstuff.Lock()
	defer n.hotstuff.Unlock()

	n.hotstuff.waitingCommands[cmd] = struct{}{}
}

// Store stores a block in the blockchain.
func (n *node) Store(blk *types.Block){
	n.hotstuff.blockChain.Store(blk)
}


// Get retrieves a block given its hash, attempting to fetching it from other replicas if necessary.
func (n *node) Get(hash types.Hash) (*types.Block, bool){
	return n.hotstuff.blockChain.Get(hash)
}


// Extends checks if the given block extends the branch of the target hash.
func (n *node) Extends(block, target *types.Block) bool{
	return n.hotstuff.blockChain.Extends(block, target)
}


// Commit adds the block hash to the committed blocks list.
func (n *node) Commit(block *types.Block) error{
	return n.hotstuff.blockChain.Commit(block)
}

// ------------------------ PUBLIC INTERFACE -------------------------------------------



func hotstuffNew(node *node) Hotstuff {
	crypto := crypto.New(bls12.New())
	leader := &RRLeader{n: node.conf.HotstuffConfiguration.N}
	impl := NewImpl(!node.conf.HotstuffConfiguration.UseTwoChain)
	blockChain := NewHSStore()
	synchronizer := NewSync(node.conf.HotstuffConfiguration.ViewTimeout)


	return Hotstuff{
		node: node,
		waitingCommands: make(map[types.Command]struct{}),
		conf: node.conf.HotstuffConfiguration,
		crypto: crypto,
		leaderRotation: leader,
		impl: impl,
		blockChain: blockChain,
		synchronizer: synchronizer,
	}
}

func (hs *Hotstuff) hotstuffInit() {
	hs.impl.Init(hs.node.log, hs.blockChain, hs.synchronizer)
	hs.synchronizer.Init(hs.node, hs.blockChain, hs, hs.leaderRotation)
}

func(hs *Hotstuff) getNextCommand() (types.Command, bool){
	hs.Lock()
	defer hs.Unlock()

	for cmd := range hs.waitingCommands {
		delete(hs.waitingCommands, cmd)
        return cmd, true
    }
    return "", false
}


func (hs *Hotstuff) CommittedBlock() *types.Block {
	hs.Lock()
	defer hs.Unlock()
	return hs.bExec
}

// StopVoting ensures that no voting happens in a view earlier than `view`.
func (hs *Hotstuff) StopVoting(view types.View) {
	if hs.lastVote < view {
		hs.lastVote = view
	}
}

// Propose creates a new proposal.
func (hs *Hotstuff) Propose(cert types.SyncInfo) error {
	hs.node.log.Debug().Msg("Propose")

	qc, ok := cert.QC()
	if ok {
		// tell the acceptor that the previous proposal succeeded.
		if _, ok := hs.blockChain.Get(qc.BlockHash()); !ok {
			hs.node.log.Error().Msgf("Could not find block for QC: %s", qc)
		}
	}

	// TODO fabrice: How to implement command Queue
	cmd, ok := hs.getNextCommand()
	if !ok {
		hs.node.log.Debug().Msg("Propose: No command")
		return nil
	}

	var proposal types.HSProposeMsg
	if proposer, ok := hs.impl.(ProposeRuler); ok {
		proposal, ok = proposer.ProposeRule(cert, cmd)
		if !ok {
			hs.node.log.Debug().Msg("Propose: No block")
			return nil
		}
	} else {
		proposal = types.HSProposeMsg{
			ID: hs.conf.ID,
			Block: types.NewBlock(
				qc.BlockHash(),
				qc,
				cmd,
				hs.synchronizer.View(),
				hs.conf.ID,
			),
		}

		if aggQC, ok := cert.AggQC(); ok && hs.conf.UseTwoChain {
			proposal.AggregateQC = &aggQC
		}
	}

	hs.blockChain.Store(proposal.Block)

	transpMsg, err := hs.node.conf.MessageRegistry.MarshalMessage(&proposal)
	if err != nil {
		return err
	}
	return hs.node.Broadcast(transpMsg)
}

func (hs *Hotstuff) OnPropose(proposal types.HSProposeMsg) error { //nolint:gocyclo
	hs.node.log.Debug().Msgf("OnPropose: %v", proposal.Block)

	block := proposal.Block

	if hs.conf.UseTwoChain && proposal.AggregateQC != nil {
		highQC, ok := hs.crypto.VerifyAggregateQC(*proposal.AggregateQC)
		if !ok {
			hs.node.log.Warn().Msg("OnPropose: failed to verify aggregate QC")
			return xerrors.Errorf("OnPropose: failed to verify aggregate QC")
		}
		// NOTE: for simplicity, we require that the highQC found in the AggregateQC equals the QC embedded in the block.
		if !block.QuorumCert().Equals(highQC) {
			hs.node.log.Warn().Msg("OnPropose: block QC does not equal highQC")
			return xerrors.Errorf("OnPropose: block QC does not equal highQC")
		}
	}

	if !hs.crypto.VerifyQuorumCert(block.QuorumCert()) {
		hs.node.log.Info().Msg("OnPropose: invalid QC")
		return xerrors.Errorf("OnPropose: invalid QC")
	}

	// ensure the block came from the leader.
	if proposal.ID != hs.leaderRotation.GetLeader(block.View()) {
		hs.node.log.Info().Msg("OnPropose: block was not proposed by the expected leader")
		return xerrors.Errorf("OnPropose: block was not proposed by the expected leader")
	}

	if !hs.impl.VoteRule(proposal) {
		hs.node.log.Info().Msg("OnPropose: Block not voted for")
		return xerrors.Errorf("OnPropose: Block not voted for")
	}

	if _, ok := hs.blockChain.Get(block.QuorumCert().BlockHash()); !ok {
		hs.node.log.Info().Msg("OnPropose: Failed to fetch qcBlock")
	}

	// block is safe and was accepted
	hs.blockChain.Store(block)

	if b := hs.impl.CommitRule(block); b != nil {
		hs.commit(b)
	}
	err := hs.synchronizer.AdvanceView(types.NewSyncInfo().WithQC(block.QuorumCert()))
	if err != nil {
		return err;
	}

	if block.View() <= hs.lastVote {
		hs.node.log.Info().Msg("OnPropose: block view too old")
		return xerrors.Errorf("OnPropose: block view too old")
	}

	pc, err := hs.crypto.CreatePartialCert(block)
	if err != nil {
		hs.node.log.Error().Msgf("OnPropose: failed to sign block: %s", err.Error())
		return err
	}

	hs.lastVote = block.View()

	// TODO fabrice: register handler for vote responses

	leaderID := hs.leaderRotation.GetLeader(hs.lastVote + 1)

	voteMsg := types.HSVoteMsg{
		ID: hs.conf.ID,
		PartialCert: pc,
		Deferred: false,
	}

	voteTransport, err := hs.node.conf.MessageRegistry.MarshalMessage(&voteMsg)
	if err != nil {
		return err
	}
	privMsg := types.PrivateMessage{
		Recipients: map[string]struct{}{string(leaderID): {}},
		Msg: &voteTransport,
	}
	privTransport, err := hs.node.conf.MessageRegistry.MarshalMessage(&privMsg)
	if err != nil {
		return err
	}

	return hs.node.Broadcast(privTransport);
}

func (hs *Hotstuff) commit(block *types.Block) error {
	hs.Lock()
	// can't recurse due to requiring the mutex, so we use a helper instead.
	err := hs.commitInner(block)
	hs.Unlock()

	if err != nil {
		hs.node.log.Warn().Msgf("failed to commit: %v", err)
		return err
	}
	return nil
}

// recursive helper for commit
func (hs *Hotstuff) commitInner(block *types.Block) error {
	if hs.bExec.View() >= block.View() {
		return nil
	}
	if parent, ok := hs.blockChain.Get(block.Parent()); ok {
		err := hs.commitInner(parent)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("failed to locate block: %s", block.Parent())
	}
	hs.node.log.Debug().Msgf("EXEC: %v", block)
	err := hs.blockChain.Commit(block)
	if err != nil {
		return err
	}
	// TODO fabrice: How to execute command?
	// hs.executor.Exec(block)
	hs.bExec = block
	return nil
}

// ChainLength returns the number of blocks that need to be chained together in order to commit.
func (hs *Hotstuff) ChainLength() int {
	return hs.impl.ChainLength()
}


// ------------------------------- VOTER -----------------------------------------------------
// OnVote handles an incoming vote.
func (hs *Hotstuff) OnVote(vote types.HSVoteMsg) error {
	cert := vote.PartialCert
	hs.node.log.Debug().Msgf("OnVote(%d): %.8s", vote.ID, cert.BlockHash())

	var (
		block *types.Block
		ok    bool
	)
	
	// if the block has not arrived at this point we will try to fetch it.
	block, ok = hs.blockChain.Get(cert.BlockHash())
	if !ok {
		hs.node.log.Debug().Msgf("Could not find block for vote: %.8s.", cert.BlockHash())
		return xerrors.Errorf("Could not find block for vote: %.8s.", cert.BlockHash())
	}
	

	if block.View() <= hs.synchronizer.HighQC().View() {
		// too old
		return nil
	}

	return hs.verifyCert(cert, block)
}

func (hs *Hotstuff) verifyCert(cert types.PartialCert, block *types.Block) error {
	if !hs.crypto.VerifyPartialCert(cert) {
		hs.node.log.Info().Msg("OnVote: Vote could not be verified!")
		return xerrors.Errorf("OnVote: Vote could not be verified!")
	}

	hs.Lock()
	defer hs.Unlock()

	// this defer will clean up any old votes in verifiedVotes
	defer func() {
		// delete any pending QCs with lower height than bLeaf
		for k := range hs.verifiedVotes {
			if block, ok := hs.blockChain.Get(k); ok {
				if block.View() <= hs.synchronizer.HighQC().View() {
					delete(hs.verifiedVotes, k)
				}
			} else {
				delete(hs.verifiedVotes, k)
			}
		}
	}()

	votes := hs.verifiedVotes[cert.BlockHash()]
	votes = append(votes, cert)
	hs.verifiedVotes[cert.BlockHash()] = votes

	if len(votes) < hs.conf.Quorum {
		return nil
	}

	qc, err := hs.crypto.CreateQuorumCert(block, votes)
	if err != nil {
		hs.node.log.Info().Msgf("OnVote: could not create QC for block: %s", err.Error())
		return err
	}
	delete(hs.verifiedVotes, cert.BlockHash())

	// TODO fabrice: change to the next view
	return hs.synchronizer.OnNewView(types.HSNewViewMsg{ID: hs.conf.ID, SyncInfo: types.NewSyncInfo().WithQC(qc)})
}
// ------------------------------- VOTER -----------------------------------------------------





 // ------------------------------- RULES IMPL ------------------------------------------
type Rules interface {
	// VoteRule decides whether to vote for the block.
	VoteRule(proposal types.HSProposeMsg) bool
	// CommitRule decides whether any ancestor of the block can be committed.
	// Returns the youngest ancestor of the block that can be committed.
	CommitRule(*types.Block) *types.Block
	// ChainLength returns the number of blocks that need to be chained together in order to commit.
	ChainLength() int
	// initialize with other modules
	Init(log zerolog.Logger, blkChain peer.BlockChain, synchronizer modules.Synchronizer)
}

// ProposeRuler is an optional interface that adds a ProposeRule method.
// This allows implementors to specify how new blocks are created.
type ProposeRuler interface {
	// ProposeRule creates a new proposal.
	ProposeRule(cert types.SyncInfo, cmd types.Command) (proposal types.HSProposeMsg, ok bool)
}

type ChainedHotStuff struct {
	blockChain peer.BlockChain
	synchronizer modules.Synchronizer
	log     zerolog.Logger
	useThreeChained bool

	// protocol variables

	bLock *types.Block // the currently locked block
}

// New returns a new chainedhotstuff instance.
func NewImpl(useThreeChained bool) Rules {
	return &ChainedHotStuff{
		bLock: peer.GetGenesis(),
		useThreeChained: useThreeChained,
	}
}

func (ch * ChainedHotStuff) Init(log zerolog.Logger, blkChain peer.BlockChain, synchronizer modules.Synchronizer) {
	ch.log = log;
	ch.blockChain = blkChain
	ch.synchronizer = synchronizer
}


func (hs *ChainedHotStuff) qcRef(qc types.QuorumCert) (*types.Block, bool) {
	if (types.Hash{}) == qc.BlockHash() {
		return nil, false
	}
	return hs.blockChain.Get(qc.BlockHash())
}

// CommitRule decides whether an ancestor of the block should be committed.
func (hs *ChainedHotStuff) CommitRule(block *types.Block) *types.Block {
	block1, ok := hs.qcRef(block.QuorumCert())
	if !ok {
		return nil
	}

	// Note that we do not call UpdateHighQC here.
	// This is done through AdvanceView, which the Consensus implementation will call.
	hs.log.Debug().Msgf("PRE_COMMIT: ", block1)

	block2, ok := hs.qcRef(block1.QuorumCert())
	if !ok {
		return nil
	}

	if hs.useThreeChained {
		if block2.View() > hs.bLock.View() {
			hs.log.Debug().Msgf("COMMIT: ", block2)
			hs.bLock = block2
		}
	
		block3, ok := hs.qcRef(block2.QuorumCert())
		if !ok {
			return nil
		}
	
		if block1.Parent() == block2.Hash() && block2.Parent() == block3.Hash() {
			hs.log.Debug().Msgf("DECIDE: ", block3)
			return block3
		}
	} else {
		if block.Parent() == block1.Hash() && block.View() == block1.View()+1 &&
		block1.Parent() == block2.Hash() && block1.View() == block2.View()+1 {
			hs.log.Debug().Msgf("COMMIT: ", block2)
			return block2
		}
	}

	return nil
	
}

// VoteRule decides whether to vote for the proposal or not.
func (hs *ChainedHotStuff) VoteRule(proposal types.HSProposeMsg) bool {
	if hs.useThreeChained {
		block := proposal.Block
		
		qcBlock, haveQCBlock := hs.blockChain.Get(block.QuorumCert().BlockHash())
		
		safe := false
		if haveQCBlock && qcBlock.View() > hs.bLock.View() {
			safe = true
		} else {
			hs.log.Debug().Msgf("OnPropose: liveness condition failed")
			// check if this block extends bLock
			if hs.blockChain.Extends(block, hs.bLock) {
				safe = true
			} else {
				hs.log.Debug().Msgf("OnPropose: safety condition failed")
			}
		}
		
		return safe
	} else {
		if proposal.AggregateQC != nil {
			hqcBlock, ok := hs.blockChain.Get(proposal.Block.QuorumCert().BlockHash())
			return ok && hs.blockChain.Extends(proposal.Block, hqcBlock)
		}
		return proposal.Block.View() >= hs.synchronizer.View() &&
			proposal.Block.View() == proposal.Block.QuorumCert().View()+1
	}
}

// ChainLength returns the number of blocks that need to be chained together in order to commit.
func (hs *ChainedHotStuff) ChainLength() int {
	if hs.useThreeChained {
		return 3
	}else{
		return 2
	}
}



// ------------------------------- RULES IMPL ------------------------------------------
// ------------------- LEADER ---------------------------------

type ContantLeader struct {
	modules.LeaderRotation
	leader types.ID
}

func (l *ContantLeader) GetLeader(types.View) types.ID{
	return l.leader
}

type RRLeader struct {
	modules.LeaderRotation
	n int
}


func (l *RRLeader) GetLeader(view types.View) types.ID{
	return types.ID(view%types.View(l.n))
}

// ----------------------------------------- BLOCKCHAIN ---------------------------------------------------

// HSStore implements peer.BlockChain

type HSStore struct {
	sync.RWMutex
	chain map[types.Hash]*types.Block
	// Contains in value the timestamps of uncomitted block at point of chain entry.
	uncommittedBlocks map[types.Hash]time.Time
	// Contains in value duration for committed blocks between chain entry and block commit.
	committedBlocks map[types.Hash]time.Duration
}

func NewHSStore() peer.BlockChain {
	return &HSStore{
		chain: make(map[types.Hash]*types.Block),
		uncommittedBlocks: make(map[types.Hash]time.Time),
		committedBlocks: make(map[types.Hash]time.Duration),
	}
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

// ----------------------------------------- BLOCKCHAIN ---------------------------------------------------
