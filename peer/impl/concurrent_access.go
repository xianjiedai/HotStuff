package impl

import (
	"math/rand"
	"sync"

	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/transport"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

//////////////////// Routing Table ////////////////////

type ThreadSafeRoutingTable struct {
	sync.RWMutex
	table      peer.RoutingTable
	neighbours map[string]struct{}
}

func (t *ThreadSafeRoutingTable) getVal(key string) (string, error) {
	t.RLock()
	defer t.RUnlock()
	val, ok := t.table[key]
	if !ok {
		return "", xerrors.Errorf("routing table does not contain entry with key %v", key)
	}
	return val, nil
}

func (t *ThreadSafeRoutingTable) update(origin, relayAddr string, local string) {
	t.Lock()
	defer t.Unlock()
	t.table[origin] = relayAddr

	// add as neighbour
	if relayAddr != local {
		t.neighbours[relayAddr] = struct{}{}
	}
}

func (t *ThreadSafeRoutingTable) sampleRandomNeighbour(exceptAddr string, n *node) (string, bool) {
	t.RLock()
	defer t.RUnlock()

	neighCount := len(t.neighbours)

	// exclude except-address from total neighbours
	_, ok := t.neighbours[exceptAddr]
	if ok {
		neighCount--
	}

	if neighCount <= 0 {
		// n.log.Warn().Msgf("%-15s: sampling random neighbour from empty table", n.conf.Socket.GetAddress())
		return "", false
	}

	randNeighI := 0
	if neighCount > 1 {
		randNeighI = rand.Intn(neighCount - 1)
	}
	i := 0
	for k := range t.neighbours {
		if k == exceptAddr {
			continue
		}
		if i == randNeighI {
			return k, true
		}
		i++
	}
	n.log.Error().Msgf("error sampling a random neighbour %v from table with len %v", randNeighI, neighCount)
	return "", false
}

func (t *ThreadSafeRoutingTable) GetNeighbours(n *node) map[string]struct{} {
	t.RLock()
	defer t.RUnlock()
	newMap := make(map[string]struct{})
	for k, v := range t.neighbours {
		newMap[k] = v
	}
	return newMap
}

//////////////////// Rumor Storage ////////////////////

type RumorStorage struct {
	sync.RWMutex
	statusMessage types.StatusMessage
	rumors        map[string]map[uint]types.Rumor
}

func (t *RumorStorage) CopyStatusMessage() types.StatusMessage {
	t.RLock()
	defer t.RUnlock()

	newMsg := make(map[string]uint)
	for k, v := range t.statusMessage {
		newMsg[k] = v
	}
	return newMsg
}

func (t *RumorStorage) tryAddRumor(peer string, seq uint, rumor types.Rumor) error {
	t.Lock()
	defer t.Unlock()
	_, ok := t.statusMessage[peer]
	if !ok {
		// init peer
		t.rumors[peer] = make(map[uint]types.Rumor)
		t.statusMessage[peer] = 0
	}
	if t.statusMessage[peer]+1 != seq {
		return xerrors.Errorf("error inserting new rumor: seq %v not expected. Current seq: %v", seq, t.statusMessage[peer])
	}

	t.statusMessage[peer]++
	t.rumors[peer][seq] = rumor
	return nil
}

func (t *RumorStorage) getRumorsFrom(peer string, from uint) ([]types.Rumor, error) {
	t.RLock()
	defer t.RUnlock()
	lastSeq := t.statusMessage[peer]
	if lastSeq < from {
		return nil, xerrors.Errorf("error getting stored rumors. last seq: %v, requested from %v", lastSeq, from)
	}
	result := make([]types.Rumor, lastSeq-from+1)
	for i := from; i <= lastSeq; i++ {
		result[i-from] = t.rumors[peer][i]
	}
	return result, nil
}

func (t *RumorStorage) getVal(key string) uint {
	t.RLock()
	defer t.RUnlock()
	val, ok := t.statusMessage[key]
	if !ok {
		return 0
	}
	return val
}


func (t *RumorStorage) createOwnRumor(origin string, msg transport.Message) types.Rumor {
	t.Lock()
	defer t.Unlock()
	
	_, ok := t.statusMessage[origin]
	if !ok {
		// init peer
		t.rumors[origin] = make(map[uint]types.Rumor)
		t.statusMessage[origin] = 0
	}
	seq := t.statusMessage[origin]+1;
	rumor := types.Rumor{
		Origin:   origin,
		Sequence: seq,
		Msg:      &msg,
	}
	t.statusMessage[origin] = seq
	t.rumors[origin][seq] = rumor

	return rumor
}

//////////////////// Ack Table ////////////////////

type AckTable struct {
	sync.Mutex
	receivedAcks map[string]uint
}

func AddAckWaitEntry(n *node, pktID string) error {
	n.ackTable.Lock()
	defer n.ackTable.Unlock()

	_, ok := n.ackTable.receivedAcks[pktID]
	if ok {
		n.log.Error().Msgf("already waiting for ack with id %v", pktID)
		return xerrors.Errorf("%-15s: already waiting for ack with packetId: %v", n.conf.Socket.GetAddress(), pktID)
	}
	n.ackTable.receivedAcks[pktID] = 0
	return nil
}

func GetAckWaitEntry(n *node, pktID string) (uint, bool) {
	n.ackTable.Lock()
	defer n.ackTable.Unlock()

	val, ok := n.ackTable.receivedAcks[pktID]
	return val, ok
}

func RemoveAckWaitEntry(n *node, pktID string) {
	n.ackTable.Lock()
	defer n.ackTable.Unlock()
	delete(n.ackTable.receivedAcks, pktID)
}

//////////////////// Wait Table ////////////////////

type WaitTable struct {
	sync.RWMutex
	table map[string]chan types.DataReplyMessage
}

func (t *WaitTable) AddEntry(n *node, id string) error {
	t.Lock()
	defer t.Unlock()
	_, ok := t.table[id]
	if ok {
		return xerrors.Errorf("%-15s: already waiting for ack with packetId: %v", n.conf.Socket.GetAddress(), id)
	}
	t.table[id] = make(chan types.DataReplyMessage)
	return nil
}

func (t *WaitTable) GetEntry(n *node, id string) (chan types.DataReplyMessage, bool) {
	t.RLock()
	defer t.RUnlock()
	val, ok := t.table[id]
	return val, ok
}

func (t *WaitTable) RemoveEntry(n *node, id string) {
	t.Lock()
	defer t.Unlock()
	delete(t.table, id)
}

//////////////////// Wait-Batch Table ////////////////////

type MultiRequestWaitTable struct {
	sync.RWMutex
	requests map[string]RequestTracker // maps requestId to waitbatchId
}

type MultiRequest struct {
	totalReplyTarget   uint
	totalReplyReceived uint
	fileInfos          []types.FileInfo
	requestIDs         []string
	notifyChannel      chan []types.FileInfo
}

type RequestTracker struct {
	replyTarget   uint
	replyReceived uint
	multiRequest  *MultiRequest
}

func (t *MultiRequestWaitTable) AddRequestTracker(id string, tracker RequestTracker, n *node) {
	t.Lock()
	defer t.Unlock()
	t.requests[id] = tracker
}

func (t *MultiRequestWaitTable) AddReply(msg types.SearchReplyMessage, n *node) error {
	t.Lock()
	defer t.Unlock()
	// get request tracker and update
	tracker, ok := t.requests[msg.RequestID]
	if !ok {
		return xerrors.Errorf("%-15s: reply %v not expected", n.conf.Socket.GetAddress(), msg.RequestID)
	}
	if tracker.multiRequest.totalReplyReceived >= tracker.multiRequest.totalReplyTarget {
		return xerrors.Errorf("multi-request already received %v replies out of target %v",
			len(tracker.multiRequest.fileInfos), tracker.multiRequest.totalReplyTarget)
	}
	if tracker.replyReceived >= tracker.replyTarget {
		return xerrors.Errorf("request %v already received %v replies out of target %v",
			msg.RequestID, tracker.replyReceived, tracker.replyTarget)
	}
	tracker.multiRequest.fileInfos = append(tracker.multiRequest.fileInfos, msg.Responses...)
	tracker.multiRequest.totalReplyReceived++
	tracker.replyReceived++
	// store tracker back into map
	t.requests[msg.RequestID] = tracker

	// notify if all replies have been received
	if tracker.multiRequest.totalReplyReceived == tracker.multiRequest.totalReplyTarget {
		tracker.multiRequest.notifyChannel <- tracker.multiRequest.fileInfos
	}
	return nil
}

func (t *MultiRequestWaitTable) GetReplies(multiRequest *MultiRequest, n *node) ([]types.FileInfo, error) {
	t.RLock()
	defer t.RUnlock()
	return multiRequest.fileInfos, nil
}

func (t *MultiRequestWaitTable) Delete(multiRequest MultiRequest) {
	t.Lock()
	defer t.Unlock()

	if multiRequest.notifyChannel != nil {
		close(multiRequest.notifyChannel)
	}
	for _, id := range multiRequest.requestIDs {
		delete(t.requests, id)
	}
}

//////////////////// Catalog ////////////////////

type ThreadSafeCatalog struct {
	sync.RWMutex
	catalog peer.Catalog
}

func (catalog *ThreadSafeCatalog) Clone() peer.Catalog {
	catalog.Lock()
	defer catalog.Unlock()
	result := make(map[string]map[string]struct{})
	for k, v := range catalog.catalog {
		result[k] = make(map[string]struct{})
		for kk, vv := range v {
			result[k][kk] = vv
		}
	}
	return result
}

func (catalog *ThreadSafeCatalog) Insert(hashKey string, peer string, n *node) {
	catalog.Lock()
	defer catalog.Unlock()
	_, ok := catalog.catalog[hashKey]
	if !ok {
		// first peer for hashKey
		catalog.catalog[hashKey] = make(map[string]struct{})
	}
	catalog.catalog[hashKey][peer] = struct{}{}
}

func (catalog *ThreadSafeCatalog) Remove(hashKey string, peer string, n *node) {
	catalog.Lock()
	defer catalog.Unlock()
	_, ok := catalog.catalog[hashKey]
	if !ok {
		return
	}
	delete(catalog.catalog[hashKey], peer)
}

//////////////////// Catalog ////////////////////

type ThreadSafeStringMap struct {
	sync.RWMutex
	table map[string]struct{}
}

// returns false if value already in map
func (t *ThreadSafeStringMap) Insert(val string) bool {
	t.Lock()
	defer t.Unlock()
	_, ok := t.table[val]
	if ok {
		return false
	}
	t.table[val] = struct{}{}
	return true
}
