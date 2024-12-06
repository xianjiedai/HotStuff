package impl

import (
	"fmt"
	"sync"

	"github.com/rs/zerolog"
	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)


type Hotstuff struct {
	node *node
	
	impl Rules
	
	blockChain     modules.BlockChain
	conf 		   peer.HotstuffConfiguration
	crypto         modules.Crypto
	leaderRotation modules.LeaderRotation
	synchronizer   modules.Synchronizer
	
	
	sync.Mutex
	waitingCommands map[types.Command]struct{}
	lastVote types.View

	bExec *types.Block
	verifiedVotes map[types.Hash][]types.PartialCert // verified votes that could become a QC
}

func hotstuffInit(node *node) Hotstuff {
	return Hotstuff{
		node: node,
		waitingCommands: make(map[types.Command]struct{}),
		conf: node.conf.HotstuffConfiguration,
		crypto: node.conf.HotstuffConfiguration.Crypto,
		leaderRotation: node.conf.HotstuffConfiguration.Leader,
		impl: NewImpl(node.log, nil, nil, !node.conf.HotstuffConfiguration.UseTwoChain),
	}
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
func (hs *Hotstuff) Propose(cert types.SyncInfo) {
	hs.node.log.Debug().Msg("Propose")

	qc, ok := cert.QC()
	if ok {
		// tell the acceptor that the previous proposal succeeded.
		if _, ok := hs.blockChain.Get(qc.BlockHash()); !ok {
			hs.node.log.Error().Msgf("Could not find block for QC: %s", qc)
		}
	}

	// TODO fabrice: How to implement command Queue
	cmd, ok := hs.commandQueue.Get(ctx)
	if !ok {
		hs.node.log.Debug().Msg("Propose: No command")
		return
	}

	var proposal types.HSProposeMsg
	if proposer, ok := hs.impl.(ProposeRuler); ok {
		proposal, ok = proposer.ProposeRule(cert, cmd)
		if !ok {
			hs.node.log.Debug().Msg("Propose: No block")
			return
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

	// TODO fabrice Broadcast proposal
	// hs.node.Broadcast(proposal)
	
	// self vote
	// hs.OnPropose(proposal)
}

func (hs *Hotstuff) OnPropose(proposal types.HSProposeMsg) { //nolint:gocyclo
	hs.node.log.Debug().Msgf("OnPropose: %v", proposal.Block)

	block := proposal.Block

	if hs.conf.UseTwoChain && proposal.AggregateQC != nil {
		highQC, ok := hs.crypto.VerifyAggregateQC(*proposal.AggregateQC)
		if !ok {
			hs.node.log.Warn().Msg("OnPropose: failed to verify aggregate QC")
			return
		}
		// NOTE: for simplicity, we require that the highQC found in the AggregateQC equals the QC embedded in the block.
		if !block.QuorumCert().Equals(highQC) {
			hs.node.log.Warn().Msg("OnPropose: block QC does not equal highQC")
			return
		}
	}

	if !hs.crypto.VerifyQuorumCert(block.QuorumCert()) {
		hs.node.log.Info().Msg("OnPropose: invalid QC")
		return
	}

	// ensure the block came from the leader.
	if proposal.ID != hs.leaderRotation.GetLeader(block.View()) {
		hs.node.log.Info().Msg("OnPropose: block was not proposed by the expected leader")
		return
	}

	if !hs.impl.VoteRule(proposal) {
		hs.node.log.Info().Msg("OnPropose: Block not voted for")
		return
	}

	if _, ok := hs.blockChain.Get(block.QuorumCert().BlockHash()); !ok {
		hs.node.log.Info().Msg("OnPropose: Failed to fetch qcBlock")
	}

	// block is safe and was accepted
	hs.blockChain.Store(block)

	if b := hs.impl.CommitRule(block); b != nil {
		hs.commit(b)
	}
	hs.synchronizer.AdvanceView(types.NewSyncInfo().WithQC(block.QuorumCert()))

	if block.View() <= hs.lastVote {
		hs.node.log.Info().Msg("OnPropose: block view too old")
		return
	}

	pc, err := hs.crypto.CreatePartialCert(block)
	if err != nil {
		hs.node.log.Error().Msgf("OnPropose: failed to sign block: %s", err.Error())
		return
	}

	hs.lastVote = block.View()

	// TODO fabrice: register handler for vote responses

	leaderID := hs.leaderRotation.GetLeader(hs.lastVote + 1)

	// TODO fabrice: send vote to leader: LeaderID
}

func (hs *Hotstuff) commit(block *types.Block) {
	hs.Lock()
	// can't recurse due to requiring the mutex, so we use a helper instead.
	err := hs.commitInner(block)
	hs.Unlock()

	if err != nil {
		hs.node.log.Warn().Msgf("failed to commit: %v", err)
		return
	}

	// prune the blockchain and handle forked blocks
	forkedBlocks := hs.blockChain.PruneToHeight(block.View())
	for _, block := range forkedBlocks {
		// TODO fabrice: remove from blockchain ?
	}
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
func (hs *Hotstuff) OnVote(vote types.HSVoteMsg) {
	cert := vote.PartialCert
	hs.node.log.Debug().Msgf("OnVote(%d): %.8s", vote.ID, cert.BlockHash())

	var (
		block *types.Block
		ok    bool
	)

	if !vote.Deferred {
		// first, try to get the block from the local cache
		block, ok = hs.blockChain.LocalGet(cert.BlockHash())
		if !ok {
			// if that does not work, we will try to handle this event later.
			// hopefully, the block has arrived by then.
			hs.node.log.Debug().Msgf("Local cache miss for block: %.8s", cert.BlockHash())
			vote.Deferred = true
			// TODO fabrice: Get the Block for the current vote message
			//hs.eventLoop.DelayUntil(types.HSProposeMsg{}, vote)
			return
		}
	} else {
		// if the block has not arrived at this point we will try to fetch it.
		block, ok = hs.blockChain.Get(cert.BlockHash())
		if !ok {
			hs.node.log.Debug().Msgf("Could not find block for vote: %.8s.", cert.BlockHash())
			return
		}
	}

	if block.View() <= hs.synchronizer.HighQC().View() {
		// too old
		return
	}

	hs.verifyCert(cert, block)
	
}

func (hs *Hotstuff) verifyCert(cert types.PartialCert, block *types.Block) {
	if !hs.crypto.VerifyPartialCert(cert) {
		hs.node.log.Info().Msg("OnVote: Vote could not be verified!")
		return
	}

	hs.Lock()
	defer hs.Unlock()

	// this defer will clean up any old votes in verifiedVotes
	defer func() {
		// delete any pending QCs with lower height than bLeaf
		for k := range hs.verifiedVotes {
			if block, ok := hs.blockChain.LocalGet(k); ok {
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
		return
	}

	qc, err := hs.crypto.CreateQuorumCert(block, votes)
	if err != nil {
		hs.node.log.Info().Msgf("OnVote: could not create QC for block: %s", err.Error())
		return
	}
	delete(hs.verifiedVotes, cert.BlockHash())

	// TODO fabrice: change to the next view
	// vm.eventLoop.AddEvent(hotstuff.NewViewMsg{ID: vm.opts.ID(), SyncInfo: hotstuff.NewSyncInfo().WithQC(qc)})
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
}

// ProposeRuler is an optional interface that adds a ProposeRule method.
// This allows implementors to specify how new blocks are created.
type ProposeRuler interface {
	// ProposeRule creates a new proposal.
	ProposeRule(cert types.SyncInfo, cmd types.Command) (proposal types.HSProposeMsg, ok bool)
}

type ChainedHotStuff struct {
	blockChain modules.BlockChain
	synchronizer modules.Synchronizer
	log     zerolog.Logger
	useThreeChained bool

	// protocol variables

	bLock *types.Block // the currently locked block
}

// New returns a new chainedhotstuff instance.
func NewImpl(log zerolog.Logger, blkChain modules.BlockChain, synchronizer modules.Synchronizer, useThreeChained bool) Rules {
	return &ChainedHotStuff{
		bLock: peer.GetGenesis(),
		log: log,
		blockChain: blkChain,
		synchronizer: synchronizer,
		useThreeChained: useThreeChained,
	}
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
	return types.ID(view % types.View(l.n));
}

// ------------------- LEADER ---------------------------------
