package impl

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"sync"

	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/storage"
	"go.dedis.ch/cs438/transport"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

type ProposerState int

const (
	None ProposerState = iota
	Phase1
	Phase2
	TLC
)

type PaxosPromisesMap map[string]*types.PaxosPromiseMessage

type TlcStep struct {
	accepts      map[uint]uint
	promiseCount uint
	acceptedVal  *types.PaxosValue
	acceptedID   uint
	tlcCount     int
	block        *types.BlockchainBlock
	didBroadcast bool
	maxID        uint
}
type TlcSteps map[uint]*TlcStep

type Paxos struct {
	sync.RWMutex
	tlc           uint // threshold logical clock
	tlcLock       sync.Mutex
	proposerState ProposerState
	threshold     uint
	tagLock       sync.Mutex
	// Phase 1
	promiseNotify chan struct{}
	// Phase 2
	acceptsNotify chan *types.PaxosValue
	// TLC
	tlcNotify  chan struct{}
	tlcSteps   TlcSteps
	blockStore storage.Store
}

func paxosInit(conf peer.Configuration) Paxos {
	return Paxos{
		tlc:           0,
		proposerState: None,
		threshold:     uint(conf.PaxosThreshold(conf.TotalPeers)),
		promiseNotify: nil,
		tlcSteps:      make(map[uint]*TlcStep),
		blockStore:    conf.Storage.GetBlockchainStore(),
	}
}

func (paxos *Paxos) updateMaxID(newMax uint, step *TlcStep) bool {
	if newMax > step.maxID {
		step.maxID = newMax
		return true
	}
	return false
}

func (paxos *Paxos) setState(state ProposerState) {
	paxos.proposerState = state
}

func (n *node) getAcceptedValue() *types.PaxosValue {
	tlcStep := n.addStepIfNotExists(n.paxos.tlc)
	return tlcStep.acceptedVal
}

func (n *node) addAcceptAndCheckThresh(accept *types.PaxosAcceptMessage) bool {
	if accept.Step != n.paxos.tlc {
		return false
	}
	tlcStep := n.addStepIfNotExists(accept.Step)

	tlcStep.accepts[accept.ID]++

	return tlcStep.accepts[accept.ID] >= n.paxos.threshold
}

//////////////////// TLC ////////////////////

func (n *node) addStepIfNotExists(step uint) *TlcStep {
	tlcStep, ok := n.paxos.tlcSteps[step]
	if !ok {
		tlcStep = &TlcStep{
			accepts:      make(map[uint]uint),
			tlcCount:     0,
			block:        nil,
			didBroadcast: false,
		}
		n.paxos.tlcSteps[step] = tlcStep
	}
	return tlcStep
}

func (n *node) processTlcMessage(tlcMsg *types.TLCMessage, pkt *transport.Packet) error {
	n.paxos.tlcLock.Lock()
	defer n.paxos.tlcLock.Unlock()

	n.paxos.Lock() // LOCK
	tlcStep := n.addStepIfNotExists(tlcMsg.Step)
	tlcStep.tlcCount++
	tlcStep.block = &tlcMsg.Block

	if tlcStep.acceptedID != 0 && tlcStep.acceptedID%n.conf.TotalPeers == n.conf.PaxosID%n.conf.TotalPeers {
		n.paxos.Unlock() // UNLOCK
		broadcastTlc(n, tlcStep, pkt.Msg)
	} else {
		n.paxos.Unlock() // UNLOCK
	}

	// check threshold -> try end block -> try catchup
	tlcIncremented := false
catchupLoop:
	for {
		n.paxos.Lock() // LOCK
		tlcStep = n.addStepIfNotExists(n.paxos.tlc)
		if tlcStep.tlcCount < int(n.paxos.threshold) {
			n.paxos.Unlock() // UNLOCK
			break catchupLoop
		}
		if n.paxos.proposerState == TLC && (tlcStep.acceptedID%n.conf.TotalPeers == n.conf.PaxosID%n.conf.TotalPeers) {
			n.paxos.proposerState = None
			n.paxos.tlcNotify <- struct{}{}
		}
		n.paxos.tlc++
		n.paxos.Unlock() // UNLOCK

		err := n.addBlock(tlcStep)
		if err != nil {
			return err
		}

		if !tlcIncremented {
			broadcastTlc(n, tlcStep, pkt.Msg)
		}

		tlcIncremented = true
	}
	return nil
}

func broadcastTlc(n *node, tlc *TlcStep, msg *transport.Message) {
	n.paxos.Lock() // LOCK
	if !tlc.didBroadcast {
		n.paxos.Unlock() // UNLOCK
		go func() {
			err := n.Broadcast(*msg)
			n.log.Error().Msgf("error broadcasting tlc: %v", err)
		}()
		n.paxos.Lock() // LOCK
		tlc.didBroadcast = true
	}
	n.paxos.Unlock() // UNLOCK
}

func (n *node) addBlock(tlc *TlcStep) error {
	n.paxos.Lock() // LOCK
	nextBlock := tlc.block
	buf, err := nextBlock.Marshal()
	if err != nil {
		n.paxos.Unlock() // UNLOCK
		return xerrors.Errorf("error marshalling next block: %v", err)
	}
	n.paxos.blockStore.Set(hex.EncodeToString(nextBlock.Hash), buf)
	n.paxos.blockStore.Set(storage.LastBlockKey, nextBlock.Hash)

	n.nameStore.Set(nextBlock.Value.Filename, []byte(nextBlock.Value.Metahash))
	n.paxos.Unlock() // UNLOCK

	return nil
}

func (paxos *Paxos) nextBlock(v *types.PaxosValue) (types.BlockchainBlock, error) {

	prevHash := paxos.blockStore.Get(storage.LastBlockKey)
	if prevHash == nil {
		tmpHash, err := hex.DecodeString(storage.LastBlockKey)
		if err != nil {
			return types.BlockchainBlock{}, xerrors.Errorf("error decoding hash: %v", err)
		}
		prevHash = tmpHash
	}

	h := sha256.New()
	h.Write([]byte(strconv.Itoa(int(paxos.tlc))))
	h.Write([]byte(v.Filename))
	h.Write([]byte(v.Metahash))
	h.Write(prevHash)
	hash := h.Sum(nil)

	nextBlock := types.BlockchainBlock{
		Index:    paxos.tlc,
		Hash:     hash,
		Value:    *v,
		PrevHash: prevHash,
	}

	return nextBlock, nil
}

func (n *node) createAddSendNewTlc(v *types.PaxosValue, step uint) error {
	n.paxos.Lock() // LOCK
	if n.paxos.tlc != step {
		// post-validation
		return nil
	}
	// create
	block, err := n.paxos.nextBlock(v)
	if err != nil {
		n.paxos.Unlock() // UNLOCK
		return err
	}

	// add
	tlcStep := n.paxos.tlcSteps[n.paxos.tlc]
	tlcStep.block = &block

	// send tlc
	tlcMsg := types.TLCMessage{Step: n.paxos.tlc, Block: block}
	n.paxos.Unlock() // UNLOCK
	tlcTMsg, errTlcMarshal := n.conf.MessageRegistry.MarshalMessage(&tlcMsg)
	if errTlcMarshal != nil {
		return xerrors.Errorf("error marshalling propose: %v", errTlcMarshal)
	}
	broadcastTlc(n, tlcStep, &tlcTMsg)
	return err
}
