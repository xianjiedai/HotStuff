package impl

import (
	"crypto"
	"encoding/hex"
	"errors"
	"io"
	"math/rand"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rs/xid"
	"github.com/rs/zerolog"
	"go.dedis.ch/cs438/peer"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/storage"
	"go.dedis.ch/cs438/transport"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

var (
	defaultLevel = zerolog.InfoLevel //zerolog.NoLevel

	logout = zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}
)

func init() {

	if os.Getenv("GLOG") == "no" {
		defaultLevel = zerolog.Disabled
		return
	}

	EnvLogLevel := "LLVL"
	lvl := os.Getenv(EnvLogLevel)

	switch lvl {
	case "error":
		defaultLevel = zerolog.ErrorLevel
	case "warn":
		defaultLevel = zerolog.WarnLevel
	case "info":
		defaultLevel = zerolog.InfoLevel
	case "debug":
		defaultLevel = zerolog.DebugLevel
	case "trace":
		defaultLevel = zerolog.TraceLevel
	default:
		// use default level
		//defaultLevel = zerolog.Disabled

	}
}

// NewPeer creates a new peer. You can change the content and location of this
// function but you MUST NOT change its signature and package location.
func NewPeer(conf peer.Configuration) peer.Peer {

	logger := zerolog.New(logout).Level(defaultLevel).
		With().Timestamp().Logger().
		With().Caller().Logger()

	result := &node{
		log:          logger,
		conf:         conf,
		routingTable: ThreadSafeRoutingTable{table: make(map[string]string), neighbours: make(map[string]struct{})},
		ackTable:     AckTable{receivedAcks: make(map[string]uint)},
		rumorStorage: RumorStorage{
			rumors:        make(map[string]map[uint]types.Rumor),
			statusMessage: make(map[string]uint),
		},
		waitTable:           WaitTable{table: make(map[string]chan types.DataReplyMessage)},
		multiRequestTable:   MultiRequestWaitTable{requests: make(map[string]RequestTracker)},
		blobStore:           conf.Storage.GetDataBlobStore(),
		nameStore:           conf.Storage.GetNamingStore(),
		catalog:             ThreadSafeCatalog{catalog: make(map[string]map[string]struct{})},
		processedRequestIDs: ThreadSafeStringMap{table: make(map[string]struct{})},
		paxos:               paxosInit(conf),
	}
	result.routingTable.update(conf.Socket.GetAddress(), conf.Socket.GetAddress(), conf.Socket.GetAddress())

	conf.MessageRegistry.RegisterMessageCallback(types.AckMessage{}, AckMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.ChatMessage{}, ChatMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.PrivateMessage{}, PrivateMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.EmptyMessage{}, EmptyMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.RumorsMessage{}, RumorsMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.StatusMessage{}, StatusMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.DataRequestMessage{}, DataRequestCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.DataReplyMessage{}, DataReplyCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.SearchRequestMessage{}, SearchRequestCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.SearchReplyMessage{}, SearchReplyCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.PaxosPrepareMessage{}, PaxosPrepareCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.PaxosProposeMessage{}, PaxosProposeCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.PaxosPromiseMessage{}, PaxosPromiseCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.PaxosAcceptMessage{}, PaxosAcceptCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(types.TLCMessage{}, TLCMessageCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(hs.SerdeProposeMsg{}, HSProposeCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(hs.SerdeVoteMsg{}, HSVoteCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(hs.SerdeTimeoutMsg{}, HSTimeoutCallback(result))
	conf.MessageRegistry.RegisterMessageCallback(hs.SerdeNewViewMsg{}, HSNewViewCallback(result))

	//XJ: initial hotstuff
	result.hotstuff = hotstuffNew(result)
	result.hotstuff.hotstuffInit()
	return result
}

// node implements a peer to build a Peerster system
//
// - implements peer.Peer
type node struct {
	peer.Peer
	conf                peer.Configuration
	routingTable        ThreadSafeRoutingTable
	ackTable            AckTable
	rumorStorage        RumorStorage
	waitTable           WaitTable
	multiRequestTable   MultiRequestWaitTable
	blobStore           storage.Store
	nameStore           storage.Store
	catalog             ThreadSafeCatalog
	processedRequestIDs ThreadSafeStringMap
	log                 zerolog.Logger
	stopMutex           sync.RWMutex
	stopRequested       bool
	isRunning           bool
	paxos               Paxos
	hotstuff            *Hotstuff
}

//////////////////// peer.Service ////////////////////

func (n *node) Start() error {
	n.stopRequested = false
	if n.isRunning {
		return xerrors.Errorf("%-15s: node is already running", n.conf.Socket.GetAddress())
	}
	n.isRunning = true

	n.log.Info().Msgf("%-15s: starting node", n.conf.Socket.GetAddress())
	go func() { n.mainLoop() }()
	go func() { n.antiEntropyFunc() }()
	go func() { n.heartbeatFunc() }()

	return n.SyncronizerStart()
}

func (n *node) Stop() error {
	n.stopMutex.Lock()
	defer n.stopMutex.Unlock()
	n.stopRequested = true
	return nil
}

//////////////////// peer.Messaging ////////////////////

func (n *node) Unicast(dest string, msg transport.Message) error {
	relay, errRelay := n.routingTable.getVal(dest)
	if errRelay != nil {
		return xerrors.Errorf("unknown destination address %v: %v", dest, errRelay)
	}
	source := n.conf.Socket.GetAddress()
	header := transport.NewHeader(source, source, dest)
	pkt := transport.Packet{Header: &header, Msg: &msg}
	err := n.conf.Socket.Send(relay, pkt, time.Second*1)
	if err != nil {
		n.log.Error().Msgf("%-15s: error relaying: %v", n.conf.Socket.GetAddress(), err)
		return xerrors.Errorf("socket error while trying to send unicast packet: %v", err)
	}
	return nil
}

func (n *node) Broadcast(msg transport.Message) error {
	origin := n.conf.Socket.GetAddress()
	rumor := n.rumorStorage.createOwnRumor(origin, msg)

	rumorMsg := types.RumorsMessage{Rumors: []types.Rumor{rumor}}
	rumorTransport, errMarshal := n.conf.MessageRegistry.MarshalMessage(&rumorMsg)
	if errMarshal != nil {
		return xerrors.Errorf("error marshalling rumors message: %v", errMarshal)
	}

	header := transport.NewHeader(origin, origin, origin)
	pkt := transport.Packet{Header: &header, Msg: &rumorTransport}
	go sendRumorsToRandomAndWaitForAck(n, pkt)

	localPkt := transport.Packet{Header: &header, Msg: &msg}
	errPkt := n.conf.MessageRegistry.ProcessPacket(localPkt)
	if errPkt != nil {
		return xerrors.Errorf("error processing new rumor: %v", errPkt)
	}

	return nil
}

func (n *node) AddPeer(addr ...string) {
	for _, a := range addr {
		if n.conf.Socket.GetAddress() == a {
			continue
		}
		n.routingTable.update(a, a, n.conf.Socket.GetAddress())
	}
}

func (n *node) GetRoutingTable() peer.RoutingTable {
	var clone peer.RoutingTable = make(map[string]string)
	n.routingTable.Lock()
	defer n.routingTable.Unlock()
	for k, v := range n.routingTable.table {
		clone[k] = v
	}
	return clone
}

func (n *node) SetRoutingEntry(origin, relayAddr string) {
	if relayAddr == "" {
		n.routingTable.Lock()
		delete(n.routingTable.table, origin)
		n.routingTable.Unlock()
	} else {
		n.routingTable.update(origin, relayAddr, n.conf.Socket.GetAddress())
	}
}

//////////////////// peer.DataSharing ////////////////////

func (n *node) Upload(data io.Reader) (metahash string, err error) {
	buf, err := io.ReadAll(data)
	if err != nil {
		return "", xerrors.Errorf("error uploading data: %v", err)
	}
	if len(buf) == 0 {
		return "", xerrors.Errorf("cannot upload: buffer is empty")
	}

	hashAccumulator := ""
	for pos := 0; pos < len(buf); pos += int(n.conf.ChunkSize) {
		end := min(pos+int(n.conf.ChunkSize), len(buf))
		chunk := buf[pos:end]
		metahashHex, errHash := hexHashChunk(buf[pos:end])
		if errHash != nil {
			return "", xerrors.Errorf("error hex-hashing chunk: %v", errHash)
		}
		if pos > 0 {
			hashAccumulator += peer.MetafileSep
		}
		hashAccumulator += metahashHex
		n.blobStore.Set(metahashHex, chunk)
	}

	metahashHex, errHash := hexHashChunk([]byte(hashAccumulator))
	if errHash != nil {
		return "", xerrors.Errorf("error hashing metachunk: %v", errHash)
	}
	n.blobStore.Set(metahashHex, []byte(hashAccumulator))

	return metahashHex, nil
}

func (n *node) Download(metahash string) ([]byte, error) {
	metaChunk := n.blobStore.Get(metahash)
	if len(metaChunk) == 0 {
		msg, err := n.SendDataRequestToRandomPeer(metahash)
		if err != nil {
			return nil, xerrors.Errorf("error sending data request: %v", err)
		}
		err = verifyChunk(msg.Value, metahash)
		if err != nil {
			return nil, xerrors.Errorf("error verifying metahash: %v", err)
		}
		n.blobStore.Set(metahash, msg.Value)
		metaChunk = msg.Value
	}

	buf := []byte{}
	hashKeys := strings.Split(string(metaChunk), peer.MetafileSep)
	for _, hashKey := range hashKeys {
		chunk := n.blobStore.Get(hashKey)
		if len(chunk) == 0 {
			msg, err := n.SendDataRequestToRandomPeer(hashKey)
			if err != nil {
				return nil, xerrors.Errorf("error sending data request: %v", err)
			}
			err = verifyChunk(msg.Value, hashKey)
			if err != nil {
				return nil, xerrors.Errorf("error verifying blob: %v", err)
			}
			n.blobStore.Set(hashKey, msg.Value)
			chunk = msg.Value
		}
		buf = append(buf, chunk...)
	}
	return buf, nil
}

func (n *node) Tag(name string, mh string) error {
	n.paxos.tagLock.Lock()
	defer n.paxos.tagLock.Unlock()

	// simple case: only one peer
	if n.conf.TotalPeers == 1 {
		n.paxos.Lock()
		defer n.paxos.Unlock()
		n.nameStore.Set(name, []byte(mh))
		return nil
	}

	err := n.tagInit(name)
	if err != nil {
		return err
	}

	n.paxos.tlcNotify = make(chan struct{})

	// ---------------- Paxos Phase 1 ---------------- //
	n.paxos.setState(Phase1)

	ID := n.conf.PaxosID
	var acceptedValue *types.PaxosValue
	retryPhase1 := true
	retryPhase2 := true

	for retryPhase2 {
		for retryPhase1 {
			retryPhase1, err = n.phase1(ID, &acceptedValue, name, mh)
			if err != nil {
				return err
			}
			if !retryPhase1 {
				break
			}
			ID += n.conf.TotalPeers
		}
		retryPhase1 = true

		// ---------------- Paxos Phase 2 ---------------- //
		retryPhase2, err = n.phase2(ID, acceptedValue)
		if err != nil {
			return err
		}
		if !retryPhase2 {
			break
		}
		ID += n.conf.TotalPeers
	}
	n.paxos.Lock() // LOCK
	n.paxos.setState(TLC)
	n.paxos.Unlock() // UNLOCK

	res := n.tlcStage(acceptedValue)
	return res
}

func (n *node) tagInit(name string) error {
	n.paxos.Lock()
	defer n.paxos.Unlock()
	if n.nameStore.Get(name) != nil {
		return xerrors.Errorf("error: name tag %v already exists.", name)
	}
	if n.paxos.proposerState != None {
		return xerrors.Errorf("cannot propose new value while still being proposing the last value")
	}
	return nil
}

func (n *node) phase1(ID uint, acceptedVal **types.PaxosValue, name string, mh string) (bool, error) {
	n.paxos.Lock() // LOCK
	n.paxos.promiseNotify = make(chan struct{})
	defer close(n.paxos.promiseNotify)

	prepareMsg := types.PaxosPrepareMessage{
		Step:   n.paxos.tlc,
		ID:     ID,
		Source: n.conf.Socket.GetAddress(),
	}
	prepareTMsg, errPrepareMarshal := n.conf.MessageRegistry.MarshalMessage(&prepareMsg)
	if errPrepareMarshal != nil {
		n.paxos.Unlock() // UNLOCK
		return false, xerrors.Errorf("error marshalling prepare: %v", errPrepareMarshal)
	}

	n.paxos.Unlock() // UNLOCK

	retryPhase1 := make(chan bool)
	go func() {
		select {
		case <-n.paxos.promiseNotify:
			n.paxos.Lock() // LOCK
			*acceptedVal = n.getAcceptedValue()
			if *acceptedVal == nil {
				*acceptedVal = &types.PaxosValue{Filename: name, Metahash: mh}
			}
			n.paxos.Unlock() // UNLOCK
			retryPhase1 <- false

		case <-time.After(n.conf.PaxosProposerRetry):
			n.paxos.Lock() // LOCK
			n.paxos.proposerState = Phase1
			n.paxos.Unlock() // UNLOCK
			ID += n.conf.TotalPeers
			retryPhase1 <- true // try again
		}
	}()

	errBroadcast := n.Broadcast(prepareTMsg)
	if errBroadcast != nil {
		return false, errBroadcast
	}

	return <-retryPhase1, nil
}

func (n *node) phase2(ID uint, acceptedVal *types.PaxosValue) (bool, error) {
	n.paxos.Lock() // LOCK
	n.paxos.acceptsNotify = make(chan *types.PaxosValue)
	defer close(n.paxos.acceptsNotify)
	proposeMsg := types.PaxosProposeMessage{ID: ID, Step: n.paxos.tlc, Value: *acceptedVal}
	n.paxos.Unlock() // UNLOCK
	proposeTMsg, errProposeMarshal := n.conf.MessageRegistry.MarshalMessage(&proposeMsg)
	if errProposeMarshal != nil {
		return false, xerrors.Errorf("error marshalling propose: %v", errProposeMarshal)
	}

	retryPhase1 := make(chan bool)
	go func() {
		select {
		case acceptedVal = <-n.paxos.acceptsNotify:
			n.log.Info().Msgf("%v: accepted value %v", n.conf.Socket.GetAddress(), acceptedVal.Filename)
			retryPhase1 <- false

		case <-time.After(n.conf.PaxosProposerRetry):
			ID += n.conf.TotalPeers
			retryPhase1 <- true
		}
	}()

	errBroadcast := n.Broadcast(proposeTMsg)
	if errBroadcast != nil {
		return false, xerrors.Errorf("error broadcasting propose message: %v", errBroadcast)
	}

	return <-retryPhase1, nil
}

func (n *node) tlcStage(acceptedVal *types.PaxosValue) error {
	// ---------------- Multi-Paxos TLC Stage ---------------- //

	n.paxos.Lock() // LOCK
	nextBlock, err := n.paxos.nextBlock(acceptedVal)
	if err != nil {
		n.paxos.Unlock() // UNLOCK
		return xerrors.Errorf("error creating next block: %v", err)
	}
	tlcMsg := types.TLCMessage{Step: n.paxos.tlc, Block: nextBlock}
	n.paxos.Unlock() // UNLOCK
	tlcTMsg, errTlcMarshal := n.conf.MessageRegistry.MarshalMessage(&tlcMsg)
	if errTlcMarshal != nil {
		return xerrors.Errorf("error marshalling propose: %v", errTlcMarshal)
	}

	// broadcast and wait
	n.paxos.Lock() // LOCK
	tlcStep := n.addStepIfNotExists(n.paxos.tlc)
	tlcStep.block = &nextBlock
	n.paxos.Unlock() // UNLOCK
	go broadcastTlc(n, tlcStep, &tlcTMsg)
	<-n.paxos.tlcNotify
	// errBroad := n.Broadcast(tlcTMsg)
	// if errBroad != nil {
	// 	n.log.Error().Msgf("error broadcasting: %v", errBroad)
	// }
	return nil
}

func (n *node) Resolve(name string) (metahash string) {
	return string(n.nameStore.Get(name))
}

func (n *node) GetCatalog() peer.Catalog {
	return n.catalog.Clone()
}

func (n *node) UpdateCatalog(key string, peer string) {
	n.catalog.Insert(key, peer, n)

}

func (n *node) SearchAll(reg regexp.Regexp, budget uint, timeout time.Duration) (names []string, err error) {
	if budget == 0 {
		return []string{}, nil
	}

	// gather file names locally and remotely
	localFileNames := n.FindLocalFileNames(reg)
	remoteInfos, errSend := n.SearchAllRemote(reg, budget, timeout, "")
	if errSend != nil {
		return nil, xerrors.Errorf("error sending search request: %v", errSend)
	}
	// deduplicate using map
	fileNameMap := make(map[string]struct{})
	for _, i := range remoteInfos {
		fileNameMap[i.Name] = struct{}{}
	}
	for _, name := range localFileNames {
		fileNameMap[name] = struct{}{}
	}
	var fileNames []string
	for k := range fileNameMap {
		fileNames = append(fileNames, k)
	}
	return fileNames, nil
}

func (n *node) SearchFirst(pattern regexp.Regexp, conf peer.ExpandingRing) (name string, err error) {

	// local search
	files := n.FindLocalFileInfos(pattern)
	file, ok := n.FindFullyKnownFile(files)
	if ok {
		return file, nil
	}

	// expanding ring search
	budget := conf.Initial
	for try := 0; try < int(conf.Retry); try++ {
		infos, err := n.SearchAllRemote(pattern, budget, conf.Timeout, "")
		if err != nil {
			return "", xerrors.Errorf("error sending search request: %v", err)
		}

	outer:
		for _, info := range infos {
			for _, chunk := range info.Chunks {
				if chunk == nil {
					// not all chunks known
					continue outer
				}
			}
			return info.Name, nil
		}
		budget *= conf.Factor
	}

	return "", nil
}

//////////////////// Helper Functions ////////////////////

func (n *node) getStopRequested() bool {
	n.stopMutex.RLock()
	defer n.stopMutex.RUnlock()
	return n.stopRequested
}

func (n *node) cleanup() {
	n.isRunning = false
}

func (n *node) SendStatusToRandomNeighbour(exceptAddr string) (string, error) {
	neighAddr, ok := n.routingTable.sampleRandomNeighbour(exceptAddr, n)
	if !ok {
		// n.log.Warn().Msgf("%-15s: no random neighbour found as destination", n.conf.Socket.GetAddress())
		return "", xerrors.Errorf("no neighbour found")
	}
	errSend := n.SendStatusToNeighbour(neighAddr)
	if errSend != nil {
		// n.log.Warn().Msgf("error: %v", errSend)
		return "", xerrors.Errorf("error sending status to neighbour: %v", errSend)
	}
	return neighAddr, nil
}

func (n *node) SendStatusToNeighbour(neighAddr string) error {
	header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), neighAddr)
	n.rumorStorage.Lock()
	msg, errMarshal := n.conf.MessageRegistry.MarshalMessage(&n.rumorStorage.statusMessage)
	n.rumorStorage.Unlock()
	if errMarshal != nil {
		return xerrors.Errorf("error marshalling status message: %v", errMarshal)
	}
	statePkt := transport.Packet{Header: &header, Msg: &msg}
	errSend := n.conf.Socket.Send(neighAddr, statePkt, time.Second*1)
	if errSend != nil {
		return xerrors.Errorf("error sending broadcast packet: %v", errSend)
	}
	return nil
}

func (n *node) SendDataRequestToRandomPeer(hashKey string) (types.DataReplyMessage, error) {
	// sample random peer
	peer := ""
	randPeerI := 0

	n.catalog.Lock()
	if len(n.catalog.catalog[hashKey]) > 1 {
		randPeerI = rand.Intn(len(n.catalog.catalog[hashKey]) - 1)
	}
	i := 0
	for k := range n.catalog.catalog[hashKey] {
		if i == randPeerI {
			peer = k
			break
		}
		i++
	}
	n.catalog.Unlock()
	hop, err := n.routingTable.getVal(peer)
	if err != nil {
		return types.DataReplyMessage{}, xerrors.Errorf("error getting next hop: %v", err)
	}

	// create packet
	header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), peer)
	msg := types.DataRequestMessage{
		RequestID: xid.New().String(),
		Key:       hashKey,
	}
	var tMsg transport.Message
	tMsg, err = n.conf.MessageRegistry.MarshalMessage(msg)
	if err != nil {
		return types.DataReplyMessage{}, xerrors.Errorf("error marshalling msg: %v", err)
	}
	pkt := transport.Packet{Header: &header, Msg: &tMsg}

	// add wait entry
	err = n.waitTable.AddEntry(n, msg.RequestID)
	if err != nil {
		return types.DataReplyMessage{}, xerrors.Errorf("error adding wait table entry: %v", err)
	}
	waitChannel, _ := n.waitTable.GetEntry(n, msg.RequestID)
	defer n.waitTable.RemoveEntry(n, hashKey)

	// send and wait (blocking with timeout)
	timeout := n.conf.BackoffDataRequest.Initial
	for try := 0; try < int(n.conf.BackoffDataRequest.Retry); try++ {
		defer func() {
			timeout *= time.Duration(n.conf.BackoffDataRequest.Factor)
			try++
		}()

		err = n.conf.Socket.Send(hop, pkt, timeout)
		if err != nil {
			continue
		}

		select {
		case msg := <-waitChannel:
			n.waitTable.RemoveEntry(n, hashKey)
			err = verifyChunk(msg.Value, hashKey)
			if err != nil {
				n.catalog.Remove(hashKey, peer, n)
				break
			}
			return msg, nil
		case <-time.After(timeout):
			continue
		}
	}
	return types.DataReplyMessage{}, xerrors.Errorf("error requesting data")
}

func (n *node) SearchAllRemote(reg regexp.Regexp, budget uint,
	timeout time.Duration, exceptAddr string) ([]types.FileInfo, error) {

	neighbours, distribution, ok := n.ShuffleNeighbours(budget, exceptAddr)
	if !ok {
		return []types.FileInfo{}, nil
	}

	// send requests
	multiRequest := MultiRequest{
		fileInfos:          []types.FileInfo{},
		requestIDs:         []string{},
		totalReplyTarget:   budget,
		totalReplyReceived: 0,
		notifyChannel:      make(chan []types.FileInfo),
	}
	defer n.multiRequestTable.Delete(multiRequest)
	packets := []transport.Packet{}
	for i := 0; i < len(distribution); i++ {
		subBudget := distribution[i]
		if subBudget == 0 {
			break
		}
		header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), neighbours[i])
		msg := types.SearchRequestMessage{
			RequestID: xid.New().String(),
			Origin:    n.conf.Socket.GetAddress(),
			Pattern:   reg.String(),
			Budget:    subBudget,
		}
		tMsg, errMsg := n.conf.MessageRegistry.MarshalMessage(msg)
		if errMsg != nil {
			return nil, xerrors.Errorf("error marshalling msg: %v", errMsg)
		}
		pkt := transport.Packet{Header: &header, Msg: &tMsg}
		packets = append(packets, pkt)
		// create tracker
		tracker := RequestTracker{
			replyTarget:   subBudget,
			replyReceived: 0,
			multiRequest:  &multiRequest,
		}
		n.multiRequestTable.AddRequestTracker(msg.RequestID, tracker, n)
		multiRequest.requestIDs = append(multiRequest.requestIDs, msg.RequestID)
	}
	for _, packet := range packets {
		err := n.conf.Socket.Send(packet.Header.Destination, packet, time.Second)
		if err != nil {
			return nil, xerrors.Errorf("error sending search request: %v", err)
		}
	}

	select {
	case fileInfos := <-multiRequest.notifyChannel:
		return fileInfos, nil
	case <-time.After(timeout):
		replies, errReplies := n.multiRequestTable.GetReplies(&multiRequest, n)
		if errReplies != nil {
			return nil, xerrors.Errorf("error getting waitbatch replies: %v", errReplies)
		}
		return replies, nil
	}
}

func (n *node) ShuffleNeighbours(budget uint, exceptAddr string) ([]string, []uint, bool) {
	n.routingTable.RLock()
	neighMap := n.routingTable.GetNeighbours(n)
	n.routingTable.RUnlock()
	delete(neighMap, exceptAddr)
	neighCount := len(neighMap)
	if neighCount == 0 || budget == 0 {
		return nil, nil, false
	}
	neighbours := make([]string, neighCount)
	i := 0
	for n := range neighMap {
		neighbours[i] = n
		i++
	}
	// shuffle neighbours
	rand.New(rand.NewSource(time.Now().UnixNano()))
	rand.Shuffle(neighCount, func(i, j int) {
		neighbours[i], neighbours[j] = neighbours[j], neighbours[i]
	})
	// distribute budget among neighbours
	distribution := make([]uint, neighCount)
	for i := 0; i < int(budget); i++ {
		distribution[i%neighCount]++
	}
	return neighbours, distribution, true
}

func (n *node) FindLocalFileNames(reg regexp.Regexp) []string {
	var names []string
	n.nameStore.ForEach(func(key string, val []byte) bool {
		if reg.MatchString(key) {
			names = append(names, key)
		}
		return true
	})
	return names
}

func (n *node) FindLocalFileInfos(reg regexp.Regexp) []types.FileInfo {
	var infos []types.FileInfo
	n.nameStore.ForEach(func(key string, val []byte) bool {
		if reg.MatchString(key) {
			blob := n.blobStore.Get(string(val))
			if blob != nil {
				infos = append(infos, types.FileInfo{
					Name:     key,
					Metahash: string(val),
					Chunks:   n.FindFileChunks(strings.Split(string(blob), peer.MetafileSep)),
				})
			}
		}
		return true
	})
	return infos
}

func (n *node) FindFullyKnownFile(files []types.FileInfo) (string, bool) {
	for _, file := range files {
		metaChunk := n.blobStore.Get(file.Metahash)
		if metaChunk == nil {
			continue
		}
		found := true
		hashes := strings.Split(string(metaChunk), peer.MetafileSep)
		for _, hash := range hashes {
			chunk := n.blobStore.Get(hash)
			if chunk == nil {
				found = false
				break
			}
		}
		if found {
			return file.Name, true
		}
	}
	return "", false
}

func (n *node) FindFileChunks(hashes []string) [][]byte {
	result := make([][]byte, len(hashes))
	n.blobStore.ForEach(func(key string, val []byte) bool {
		for i, hash := range hashes {
			if key == hash {
				result[i] = []byte(hash)
				break
			}
		}
		return true
	})
	return result
}

func hexHashChunk(chunk []byte) (string, error) {
	if chunk == nil {
		return "", xerrors.Errorf("error hashing chunk: chunk is nil")
	}
	if len(chunk) <= 0 {
		return "", xerrors.Errorf("error hashing chunk: chunk is empty")
	}
	h := crypto.SHA256.New()
	h.Write(chunk)
	metahashSlice := h.Sum(nil)
	metahashHex := hex.EncodeToString(metahashSlice)
	return metahashHex, nil
}

func verifyChunk(chunk []byte, hash string) error {
	chunkHash, err := hexHashChunk(chunk)
	if err != nil {
		return xerrors.Errorf("error hashing chunk")
	}
	if hash != chunkHash {
		return xerrors.Errorf("error verifying chunk: provided hash not valid")
	}
	return nil
}

//////////////////// Background Threads ////////////////////

func (n *node) mainLoop() {
	timeout := time.Second * 1
	defer n.cleanup()
	for !n.getStopRequested() {
		pkt, err := n.conf.Socket.Recv(timeout)
		if errors.Is(err, transport.TimeoutError(timeout)) {
			//n.log.Debug().Msgf("%d timeout when receiving new packages", n.conf.HotstuffConfiguration.ID)
			continue
		}
		if err != nil {
			n.log.Error().Msgf("error during pkt receiving: %v", err)
			continue
		}
		if pkt.Header.Destination == n.conf.Socket.GetAddress() {
			// n.log.Debug().Msgf("%d got new msg:%v", n.hotstuff.conf.ID, pkt.Msg)
			err := n.conf.MessageRegistry.ProcessPacket(pkt)
			if err != nil {
				n.log.Warn().Msgf("%d: error processing message: %v", n.conf.HotstuffConfiguration.ID, err)
			}
			continue
		}

		newPkt := pkt.Copy()
		newPkt.Header.RelayedBy = n.conf.Socket.GetAddress()
		relay, errRelay := n.routingTable.getVal(newPkt.Header.Destination)
		if errRelay != nil {
			n.log.Error().Msgf("%-15s: unknown peer %v", n.conf.Socket.GetAddress(), newPkt.Header.Destination)
			continue
		}
		errSend := n.conf.Socket.Send(relay, newPkt, time.Second*1)
		if errSend != nil {
			n.log.Error().Msgf("error sending packet: %v", errSend)
		}
	}
	n.log.Info().Msgf("%-15s: stopping node", n.conf.Socket.GetAddress())
}

func (n *node) antiEntropyFunc() {
	if n.conf.AntiEntropyInterval == 0 {
		n.log.Info().Msgf("%-15s: anti entropy is deactivated", n.conf.Socket.GetAddress())
		return
	}
	_, err := n.SendStatusToRandomNeighbour("...")
	for !n.getStopRequested() {
		if err != nil {
			n.log.Warn().Msgf("error sending local status: %v", err)
		}
		time.Sleep(n.conf.AntiEntropyInterval)
		_, err = n.SendStatusToRandomNeighbour("...")
	}
}

func (n *node) heartbeatFunc() {
	if n.conf.HeartbeatInterval == 0 {
		n.log.Info().Msgf("%-15s: sending heartbeats is deactivated", n.conf.Socket.GetAddress())
		return
	}

	for !n.getStopRequested() {
		heartbeatTransport, errMarshal := n.conf.MessageRegistry.MarshalMessage(&types.EmptyMessage{})
		if errMarshal != nil {
			n.log.Error().Msgf("error marshalling heartbeat: %v", errMarshal)
		}
		err := n.Broadcast(heartbeatTransport)
		if err != nil {
			n.log.Error().Msgf("error broadcasting: %v", err)
		}

		time.Sleep(n.conf.HeartbeatInterval)
	}
}
