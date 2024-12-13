package impl

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"go.dedis.ch/cs438/peer/hotstuff/crypto/ecdsa"
	"go.dedis.ch/cs438/peer/hotstuff/serde"

	"github.com/rs/zerolog"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

type Hotstuff struct {
	chainedHS Rules

	conf       hs.Configuration
	blockChain hs.BlockChain
	log        zerolog.Logger

	crypto         modules.Crypto
	leaderRotation modules.LeaderRotation
	synchronizer   *Synchronizer

	sync.Mutex
	startedCommands int
	waitingCommands map[hs.Command]struct{}
	lastVote        hs.View

	bExec         *hs.Block
	verifiedVotes map[hs.Hash][]hs.PartialCert // verified votes that could become a QC
}

// ------------------------ PUBLIC INTERFACE -------------------------------------------
func (n *node) SetHSCommand(cmd hs.Command) {
	n.hotstuff.Lock()
	defer n.hotstuff.Unlock()

	n.hotstuff.waitingCommands[cmd] = struct{}{}
}

// Get retrieves a block given its hash, attempting to fetching it from other replicas if necessary.
func (n *node) TryPropose(cert hs.SyncInfo) error {
	err := n.Propose(cert)
	if err != nil {
		return err
	}
	return nil
}

func (n *node) LocalGet(hash hs.Hash) (*hs.Block, bool) {
	return n.hotstuff.blockChain.LocalGet(hash)
}

func (n *node) GetBlock(hash hs.Hash) (*hs.Block, bool) {
	return n.hotstuff.blockChain.LocalGet(hash)
}

// Extends checks if the given block extends the branch of the target hash.
func (n *node) Extends(block, target *hs.Block) bool {
	return n.hotstuff.blockChain.Extends(block, target)
}

func (n *node) GetBlockChain() map[hs.Hash]*hs.Block {
	return n.hotstuff.blockChain.GetBlockChain()
}

func (n *node) GetCommittedBlocks() []hs.Block {
	return n.hotstuff.blockChain.GetCommittedBlocks()
}

func (n *node) GetMeanLatency() time.Duration {
	return n.hotstuff.blockChain.GetMeanLatency()
}

// ------------------------ PUBLIC INTERFACE -------------------------------------------

func hotstuffNew(node *node) *Hotstuff {
	cryptoIns := crypto.New(ecdsa.New(node.conf.HotstuffConfiguration, node.log))
	leader := &RRLeader{n: node.conf.HotstuffConfiguration.N}
	chainedHS := NewChainedHS(!node.conf.HotstuffConfiguration.UseTwoChain)
	blockChain := hs.NewHSStore(node.conf.HotstuffConfiguration)
	synchronizer := NewSync(node.conf.HotstuffConfiguration.ViewTimeout, &node.log)

	//initial
	blockChain.Store(hs.GetGenesis())
	cryptoIns.Init(blockChain, node.conf.HotstuffConfiguration)

	return &Hotstuff{
		waitingCommands: make(map[hs.Command]struct{}),
		conf:            node.conf.HotstuffConfiguration,
		log:             node.log,
		crypto:          cryptoIns,
		leaderRotation:  leader,
		chainedHS:       chainedHS,
		blockChain:      blockChain,
		synchronizer:    synchronizer,
		verifiedVotes:   make(map[hs.Hash][]hs.PartialCert),
		bExec:           hs.GetGenesis(),
		lastVote:        0,
		startedCommands: 0,
	}
}

func (h *Hotstuff) hotstuffInit() {
	h.chainedHS.Init(h.log, h.blockChain, h.synchronizer)
	h.synchronizer.Init(h.blockChain, h.leaderRotation, h.crypto, &h.log)

	h.blockChain.Store(hs.GetGenesis())
}

func (hs *Hotstuff) getNextCommand() (hs.Command, bool) {
	hs.Lock()
	defer hs.Unlock()
	if hs.conf.MaxMessages != 0 && hs.startedCommands >= hs.conf.MaxMessages {
		return "", false
	}

	hs.startedCommands++

	/*
		for cmd := range hs.waitingCommands {
			delete(hs.waitingCommands, cmd)
			return cmd, true
		}*/

	return "CMD_MSG", true
}

func (hot *Hotstuff) CommittedBlock() *hs.Block {
	hot.Lock()
	defer hot.Unlock()
	return hot.bExec
}

// StopVoting ensures that no voting happens in a view earlier than `view`.
func (hot *Hotstuff) StopVoting(view hs.View) {
	hot.Lock()
	if hot.lastVote < view {
		hot.lastVote = view
	}
	hot.Unlock()
}

// getStopVoting ensures that no voting happens in a view earlier than `view`.
func (hot *Hotstuff) getStopVoting() hs.View {
	hot.Lock()
	defer hot.Unlock()
	return hot.lastVote
}

// Propose creates a new proposal.
func (n *node) Propose(cert hs.SyncInfo) error {

	hot := n.hotstuff
	hot.log.Debug().Msgf("Propose() is called by: %v", n.conf.HotstuffConfiguration.ID)

	qc, ok := cert.QC()
	if ok {
		// tell the acceptor that the previous proposal succeeded.
		if _, ok := hot.blockChain.LocalGet(qc.BlockHash()); !ok {
			hot.log.Error().Msgf("Could not find block for QC: %s", qc)
		}
	}

	cmd, ok := hot.getNextCommand()
	if !ok {
		hot.log.Debug().Msg("Propose: No command")
		return nil
	}

	var proposal hs.ProposeMsg
	if proposer, ok := hot.chainedHS.(ProposeRuler); ok {
		proposal, ok = proposer.ProposeRule(cert, cmd)
		if !ok {
			hot.log.Debug().Msg("Propose: No block")
			return nil
		}
	} else {
		proposal = hs.ProposeMsg{
			ID: hot.conf.ID,
			Block: hs.NewBlock(
				qc.BlockHash(),
				qc,
				cmd,
				hot.synchronizer.View(),
				hot.conf.ID,
			),
		}

		if aggQC, ok := cert.AggQC(); ok && hot.conf.UseTwoChain {
			proposal.AggregateQC = &aggQC
		}
	}

	hot.blockChain.Store(proposal.Block)

	serdePropose, err := serde.SerializeProposeMsg(proposal)
	if err != nil {
		return err
	}
	transpMsg, err := n.conf.MessageRegistry.MarshalMessage(&serdePropose)
	if err != nil {
		return err
	}
	return n.Broadcast(transpMsg)
}

func (n *node) OnPropose(proposal hs.ProposeMsg) error { //nolint:gocyclo
	hot := n.hotstuff
	hot.log.Debug().Msgf("OnPropose is called in node %v: %v", n.conf.HotstuffConfiguration.ID, proposal.Block)

	block := proposal.Block

	if hot.conf.UseTwoChain && proposal.AggregateQC != nil {
		highQC, ok := hot.crypto.VerifyAggregateQC(*proposal.AggregateQC)
		if !ok {
			hot.log.Warn().Msg("OnPropose: failed to verify aggregate QC")
			return xerrors.Errorf("OnPropose: failed to verify aggregate QC")
		}
		// NOTE: for simplicity, we require that the highQC found in the AggregateQC equals the QC embedded in the block.
		if !block.QuorumCert().Equals(highQC) {
			hot.log.Warn().Msg("OnPropose: block QC does not equal highQC")
			return xerrors.Errorf("OnPropose: block QC does not equal highQC")
		}
	}

	if !hot.crypto.VerifyQuorumCert(block.QuorumCert()) {
		hot.log.Info().Msg("OnPropose: invalid QC")
		return xerrors.Errorf("OnPropose: invalid QC")
	}

	// ensure the block came from the leader.
	if proposal.ID != hot.leaderRotation.GetLeader(block.View()) {
		hot.log.Info().Msg("OnPropose: block was not proposed by the expected leader")
		return xerrors.Errorf("OnPropose: block was not proposed by the expected leader")
	}

	if block.Proposer() != hot.leaderRotation.GetLeader(block.View()) {
		hot.log.Info().Msg("OnPropose: block was not created by the expected leader")
		return xerrors.Errorf("OnPropose: block was not created by the expected leader")
	}

	if !hot.chainedHS.VoteRule(proposal) {
		hot.log.Info().Msg("OnPropose: Block not voted for")
		return xerrors.Errorf("OnPropose: Block not voted for")
	}

	if _, ok := hot.blockChain.LocalGet(block.QuorumCert().BlockHash()); !ok {
		hot.log.Info().Msg("OnPropose: Failed to fetch qcBlock")
	}

	// block is safe and was accepted
	hot.blockChain.Store(block)

	if b := hot.chainedHS.CommitRule(block); b != nil {
		hot.commit(b)
	}
	err := n.HSAdvanceView(hs.NewSyncInfo().WithQC(block.QuorumCert()))
	if err != nil {
		return err
	}

	if block.View() <= hot.getStopVoting() {
		hot.log.Info().Msg("OnPropose: block view too old")
		return xerrors.Errorf("OnPropose: block view too old")
	}

	pc, err := hot.crypto.CreatePartialCert(block)
	if err != nil {
		hot.log.Error().Msgf("OnPropose: failed to sign block: %s", err.Error())
		return err
	}

	hot.Lock()
	hot.lastVote = block.View()
	hot.Unlock()

	leaderID := hot.leaderRotation.GetLeader(block.View() + 1)

	voteMsg := hs.VoteMsg{
		ID:          hot.conf.ID,
		PartialCert: pc,
		View:        block.View(),
	}

	serdeVoteMsg, err := serde.SerializeVoteMsg(voteMsg)
	if err != nil {
		return err
	}
	voteTransport, err := n.conf.MessageRegistry.MarshalMessage(&serdeVoteMsg)
	if err != nil {
		return err
	}

	privMsg := types.PrivateMessage{
		Recipients: map[string]struct{}{strconv.FormatUint(uint64(leaderID), 10): {}},
		Msg:        &voteTransport,
	}
	privTransport, err := n.conf.MessageRegistry.MarshalMessage(&privMsg)
	if err != nil {
		return err
	}

	hot.Lock()
	for _, v := range hot.synchronizer.voteBuffer[block.View()] {
		err := n.HSOnVote(v)
		if err != nil {
			hot.Unlock()
			return xerrors.Errorf("error voting: %v", err)
		}
	}
	delete(hot.synchronizer.voteBuffer, block.View())
	hot.Unlock()

	return n.Broadcast(privTransport)
}

func (hot *Hotstuff) commit(block *hs.Block) error {
	hot.Lock()
	// can't recurse due to requiring the mutex, so we use a helper instead.
	err := hot.commitInner(block)
	hot.Unlock()

	if err != nil {
		hot.log.Warn().Msgf("failed to commit: %v", err)
		return err
	}
	return nil
}

// recursive helper for commit
func (hot *Hotstuff) commitInner(block *hs.Block) error {
	if hot.bExec.View() >= block.View() {
		return nil
	}

	if parent, ok := hot.blockChain.LocalGet(block.Parent()); ok {
		err := hot.commitInner(parent)
		if err != nil {
			return err
		}

	} else {

		return fmt.Errorf("failed to locate block: %s", block.Parent())
	}
	hot.log.Debug().Msgf("EXEC: %v", block)
	err := hot.blockChain.Commit(block)
	if err != nil {
		return err
	}
	hot.bExec = block
	return nil
}

// ChainLength returns the number of blocks that need to be chained together in order to commit.
func (hot *Hotstuff) ChainLength() int {
	return hot.chainedHS.ChainLength()
}

// ------------------------------- VOTER -----------------------------------------------------
// OnVote handles an incoming vote.
func (n *node) HSOnVote(vote hs.VoteMsg) error {
	hot := n.hotstuff
	cert := vote.PartialCert
	hot.log.Debug().Msgf("OnVote(%d): %.8s", vote.ID, cert.BlockHash())

	var (
		block *hs.Block
		ok    bool
	)

	// if the block has not arrived at this point we will try to fetch it.
	block, ok = hot.blockChain.LocalGet(cert.BlockHash())
	if !ok {

		hot.Lock()
		hot.synchronizer.voteBuffer[vote.View] = append(hot.synchronizer.voteBuffer[vote.View], vote)
		hot.Unlock()

		hot.log.Debug().Msgf("Could not find block for vote: %.8s. Adding it to vote buffer", cert.BlockHash())
		return nil
		// return xerrors.Errorf("Could not find block for vote: %.8s.", cert.BlockHash())
	}

	if block.View() <= hot.synchronizer.HighQC().View() {
		// too old
		return nil
	}

	return n.HSverifyCert(cert, block)
}

func (n *node) HSverifyCert(cert hs.PartialCert, block *hs.Block) error {

	hot := n.hotstuff
	if !hot.crypto.VerifyPartialCert(cert) {
		hot.log.Info().Msg("OnVote: Vote could not be verified!")
		return xerrors.Errorf("OnVote: Vote could not be verified!")
	}

	hot.Lock()
	defer hot.Unlock()

	// this defer will clean up any old votes in verifiedVotes
	defer func() {
		// delete any pending QCs with lower height than bLeaf
		for k := range hot.verifiedVotes {
			if block, ok := hot.blockChain.LocalGet(k); ok {
				if block.View() <= hot.synchronizer.HighQC().View() {
					delete(hot.verifiedVotes, k)
				}
			} else {
				delete(hot.verifiedVotes, k)
			}
		}
	}()

	votes := hot.verifiedVotes[cert.BlockHash()]
	//if !ok {
	//	votes = make([]hs.PartialCert, 0)
	//	hot.verifiedVotes[cert.BlockHash()] = votes
	//}

	votes = append(votes, cert)
	hot.verifiedVotes[cert.BlockHash()] = votes
	if len(votes) < hot.conf.Quorum {
		return nil
	}

	qc, err := hot.crypto.CreateQuorumCert(block, votes)
	if err != nil {
		hot.log.Info().Msgf("OnVote: could not create QC for block: %s", err.Error())
		return err
	}

	delete(hot.verifiedVotes, cert.BlockHash())

	return n.HSOnNewView(hs.NewViewMsg{ID: hot.conf.ID, SyncInfo: hs.NewSyncInfo().WithQC(qc)})
}

// ------------------------------- VOTER -----------------------------------------------------

// ------------------------------- RULES IMPL ------------------------------------------
type Rules interface {
	// VoteRule decides whether to vote for the block.
	VoteRule(proposal hs.ProposeMsg) bool
	// CommitRule decides whether any ancestor of the block can be committed.
	// Returns the youngest ancestor of the block that can be committed.
	CommitRule(*hs.Block) *hs.Block
	// ChainLength returns the number of blocks that need to be chained together in order to commit.
	ChainLength() int
	// initialize with other modules
	Init(log zerolog.Logger, blkChain hs.BlockChain, synchronizer *Synchronizer)
}

// ProposeRuler is an optional interface that adds a ProposeRule method.
// This allows implementors to specify how new blocks are created.
type ProposeRuler interface {
	// ProposeRule creates a new proposal.
	ProposeRule(cert hs.SyncInfo, cmd hs.Command) (proposal hs.ProposeMsg, ok bool)
}

type ChainedHotStuff struct {
	blockChain      hs.BlockChain
	synchronizer    *Synchronizer
	log             zerolog.Logger
	useThreeChained bool

	// protocol variables

	bLock *hs.Block // the currently locked block
}

// New returns a new chainedhotstuff instance.
func NewChainedHS(useThreeChained bool) Rules {
	return &ChainedHotStuff{
		bLock:           hs.GetGenesis(),
		useThreeChained: useThreeChained,
	}
}

func (ch *ChainedHotStuff) Init(log zerolog.Logger, blkChain hs.BlockChain, synchronizer *Synchronizer) {
	ch.log = log
	ch.blockChain = blkChain
	ch.synchronizer = synchronizer
}

func (hot *ChainedHotStuff) qcRef(qc hs.QuorumCert) (*hs.Block, bool) {
	if (hs.Hash{}) == qc.BlockHash() {
		return nil, false
	}
	return hot.blockChain.LocalGet(qc.BlockHash())
}

// CommitRule decides whether an ancestor of the block should be committed.
func (ch *ChainedHotStuff) CommitRule(block *hs.Block) *hs.Block {
	block1, ok := ch.qcRef(block.QuorumCert())
	if !ok {
		return nil
	}

	// Note that we do not call UpdateHighQC here.
	// This is done through AdvanceView, which the Consensus implementation will call.
	ch.log.Debug().Msgf("PRE_COMMIT: %v", block1)

	block2, ok := ch.qcRef(block1.QuorumCert())
	if !ok {
		return nil
	}

	if ch.useThreeChained {
		if block2.View() > ch.bLock.View() {
			ch.log.Debug().Msgf("COMMIT: %v", block2)
			ch.bLock = block2
		}

		block3, ok := ch.qcRef(block2.QuorumCert())
		if !ok {
			return nil
		}

		if block1.Parent() == block2.Hash() && block2.Parent() == block3.Hash() {
			ch.log.Debug().Msgf("DECIDE: %v", block3)
			return block3
		}
	} else {
		if block.Parent() == block1.Hash() && block.View() == block1.View()+1 &&
			block1.Parent() == block2.Hash() && block1.View() == block2.View()+1 {
			ch.log.Debug().Msgf("COMMIT: %v", block2)
			return block2
		}
	}

	return nil

}

// VoteRule decides whether to vote for the proposal or not.
func (ch *ChainedHotStuff) VoteRule(proposal hs.ProposeMsg) bool {
	if ch.useThreeChained {
		block := proposal.Block

		qcBlock, haveQCBlock := ch.blockChain.LocalGet(block.QuorumCert().BlockHash())

		safe := false
		if haveQCBlock && qcBlock.View() > ch.bLock.View() {
			safe = true
		} else {
			ch.log.Debug().Msgf("OnPropose: liveness condition failed")
			// check if this block extends bLock
			if ch.blockChain.Extends(block, ch.bLock) {
				safe = true
			} else {
				ch.log.Debug().Msgf("OnPropose: safety condition failed")
			}
		}

		return safe
	} else {
		if proposal.AggregateQC != nil {
			hqcBlock, ok := ch.blockChain.LocalGet(proposal.Block.QuorumCert().BlockHash())
			return ok && ch.blockChain.Extends(proposal.Block, hqcBlock)
		}
		return proposal.Block.View() >= ch.synchronizer.View() &&
			proposal.Block.View() == proposal.Block.QuorumCert().View()+1
	}
}

// ChainLength returns the number of blocks that need to be chained together in order to commit.
func (ch *ChainedHotStuff) ChainLength() int {
	if ch.useThreeChained {
		return 3
	} else {
		return 2
	}
}

// ------------------------------- RULES IMPL ------------------------------------------
// ------------------- LEADER ---------------------------------

type ContantLeader struct {
	modules.LeaderRotation
	leader hs.ID
}

func (l *ContantLeader) GetLeader(hs.View) hs.ID {
	return l.leader
}

type RRLeader struct {
	modules.LeaderRotation
	n int
}

func (l *RRLeader) GetLeader(view hs.View) hs.ID {
	return hs.ID((view - 1) % hs.View(l.n))
}
