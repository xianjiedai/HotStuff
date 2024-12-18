package impl

import (
	"math/rand"
	"regexp"
	"strconv"
	"time"

	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/serde"
	"go.dedis.ch/cs438/transport"
	"go.dedis.ch/cs438/types"
	"golang.org/x/xerrors"
)

//////////////////// Hotstuff Callbacks ////////////////////

func HSProposeCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		serdeProposeMsg, ok := msg.(*hs.SerdeProposeMsg)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}
		proposeMsg := serde.DeserializeProposeMsg(*serdeProposeMsg)

		return n.OnPropose(proposeMsg)
	}
}

func HSVoteCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		serdeVoteMsg, ok := msg.(*hs.SerdeVoteMsg)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}
		n.log.Debug().Msgf("VoteCallback: %d got new Vote(%d) view:%d", n.hotstuff.conf.ID, serdeVoteMsg.ID, serdeVoteMsg.View)
		voteMsg := serde.DeserializeVoteMsg(*serdeVoteMsg)
		return n.HSOnVote(voteMsg)
	}
}

func HSTimeoutCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		serdeTimeoutMsg, ok := msg.(*hs.SerdeTimeoutMsg)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}
		timeoutMsg := serde.DeserializeTimeoutMsg(*serdeTimeoutMsg)
		return n.HSOnRemoteTimeout(timeoutMsg)
	}
}

func HSNewViewCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		serdeNewViewMsg, ok := msg.(*hs.SerdeNewViewMsg)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}
		newViewMsg := serde.DeserializeNewViewMsg(*serdeNewViewMsg)
		return n.HSOnNewView(newViewMsg)
	}
}

//////////////////// Message Callbacks ////////////////////

func AckMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		ackMsg, ok := msg.(*types.AckMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}

		n.ackTable.Lock()
		val, ok := n.ackTable.receivedAcks[ackMsg.AckedPacketID]
		if ok {
			if val != 0 {
				n.log.Warn().Msgf("%-15s: ack for packet %v was already received", n.conf.Socket.GetAddress(), ackMsg.AckedPacketID)
				n.ackTable.Unlock()
				return nil
			}
			n.ackTable.receivedAcks[ackMsg.AckedPacketID] = 1 // mark as received
		}
		n.ackTable.Unlock()

		msgT, errMarshal := n.conf.MessageRegistry.MarshalMessage(ackMsg.Status)
		if errMarshal != nil {
			return xerrors.Errorf("error marshalling status message: %v", errMarshal)
		}
		statePkt := transport.Packet{Header: pkt.Header, Msg: &msgT}
		errProcess := n.conf.MessageRegistry.ProcessPacket(statePkt)
		if errProcess != nil {
			return xerrors.Errorf("error processing packets: %v", errProcess)
		}

		return nil
	}
}

func ChatMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		chatMsg, ok := msg.(*types.ChatMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}
		n.log.Info().Msgf("%-15s: received chat msg: %v", n.conf.Socket.GetAddress(), chatMsg)
		return nil
	}
}

func PrivateMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		privateMsg, ok := msg.(*types.PrivateMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}

		_, isRecipient := privateMsg.Recipients[n.conf.Socket.GetAddress()]

		if n.conf.HotstuffConfiguration.Replicas != nil {
			n.log.Debug().Msgf("%d received msg:%s from:%s for: %v", n.conf.HotstuffConfiguration.ID, privateMsg.Msg.Type, pkt.Header.Source, privateMsg.Recipients)
			hsID := strconv.FormatUint(uint64(n.conf.HotstuffConfiguration.ID), 10)
			_, isCorrectHSID := privateMsg.Recipients[hsID]
			isRecipient = isRecipient || isCorrectHSID
		}

		if isRecipient {
			privatePkt := transport.Packet{
				Header: pkt.Header,
				Msg:    privateMsg.Msg,
			}
			errProcess := n.conf.MessageRegistry.ProcessPacket(privatePkt)
			if errProcess != nil {
				return xerrors.Errorf("error processing private pkt: %v", errProcess)
			}
		}
		return nil
	}
}

func EmptyMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		emptyMsg, ok := msg.(*types.EmptyMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T", emptyMsg)
		}
		return nil
	}
}

func RumorsMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		rumorMsg, ok := msg.(*types.RumorsMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T", msg)
		}

		rumorSource := pkt.Header.Source
		forwardRumors := false
		for _, r := range rumorMsg.Rumors {
			localSeq := n.rumorStorage.getVal(r.Origin)
			//n.log.Info().Msgf("%d, Rumor Callback %v used: %t (%d, %d)", n.hotstuff.conf.ID, r, localSeq+1 == r.Sequence, localSeq+1, r.Sequence)
			if localSeq+1 != r.Sequence {
				continue
			}
			forwardRumors = true
			n.routingTable.update(r.Origin, pkt.Header.RelayedBy, n.conf.Socket.GetAddress())

			errAdd := n.rumorStorage.tryAddRumor(r.Origin, r.Sequence, r)
			if errAdd != nil {
				n.log.Warn().Msgf("%v", errAdd)
			}

			pkt := transport.Packet{
				Header: pkt.Header,
				Msg:    r.Msg,
			}
			err := n.conf.MessageRegistry.ProcessPacket(pkt)
			if err != nil {
				return xerrors.Errorf("error processing rumor: %v", err)
			}
		}

		if rumorSource == n.conf.Socket.GetAddress() {
			return nil
		}

		errAck := sendAck(n, &pkt)
		if errAck != nil {
			return xerrors.Errorf("error sending ack: %v", errAck)
		}
		if forwardRumors {
			go sendRumorsToRandomAndWaitForAck(n, pkt)
		}

		return nil
	}
}

func StatusMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		statusMsg, ok := msg.(*types.StatusMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be status)", msg)
		}

		decodedMsg, errDecoding := decodeStatusMessage(n, *statusMsg)
		if errDecoding != nil {
			return xerrors.Errorf("error decoding status msg: %v", errDecoding)
		}

		// send status msg to remote
		if decodedMsg.remoteHasNewRumors {
			errSendRemote := n.SendStatusToNeighbour(pkt.Header.Source)
			if errSendRemote != nil {
				return xerrors.Errorf("error sending status to remote: %v", errSendRemote)
			}
		}

		// send new rumors
		if len(decodedMsg.newLocalRumors) > 0 {
			rumorMsg := types.RumorsMessage{Rumors: decodedMsg.newLocalRumors}
			rumorTransport, errMarshal := n.conf.MessageRegistry.MarshalMessage(&rumorMsg)
			if errMarshal != nil {
				return xerrors.Errorf("error marshalling rumors message: %v", errMarshal)
			}
			localAddr := n.conf.Socket.GetAddress()
			neighAddr := pkt.Header.Source
			header := transport.NewHeader(localAddr, localAddr, pkt.Header.Source)
			pktOut := transport.Packet{Header: &header, Msg: &rumorTransport}

			errSend := n.conf.Socket.Send(neighAddr, pktOut, time.Second*1)
			if errSend != nil {
				n.log.Warn().Msgf("error sending packet: %v", errSend)
			}
		}

		// send status msg with probability to random neigh
		errProb := sendStatusWithProbToRandNeigh(n, &decodedMsg, &pkt)
		if errProb != nil {
			return xerrors.Errorf("error sending status: %v", errProb)
		}

		return nil
	}
}

func DataRequestCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		dataRequestMsg, ok := msg.(*types.DataRequestMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be dataRequest)", msg)
		}
		isNew := n.processedRequestIDs.Insert(dataRequestMsg.RequestID)
		if !isNew {
			return xerrors.Errorf("request %v already processed", dataRequestMsg.RequestID)
		}

		blob := n.blobStore.Get(dataRequestMsg.Key)
		header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), pkt.Header.Source)
		message := types.DataReplyMessage{
			RequestID: dataRequestMsg.RequestID,
			Key:       dataRequestMsg.Key,
			Value:     blob,
		}
		tMessage, errMarshal := n.conf.MessageRegistry.MarshalMessage(message)
		if errMarshal != nil {
			return xerrors.Errorf("%-15s: error marshalling message: %v", n.conf.Socket.GetAddress(), errMarshal)
		}
		pktResponse := transport.Packet{
			Header: &header,
			Msg:    &tMessage,
		}
		hop, errHop := n.routingTable.getVal(pkt.Header.Source)
		if errHop != nil {
			return xerrors.Errorf("error sending data reply: %v", errHop)
		}
		errSend := n.conf.Socket.Send(hop, pktResponse, time.Second)
		if errSend != nil {
			return xerrors.Errorf("error sending data reply: %v", errSend)
		}

		return nil
	}
}

func DataReplyCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		dataReplyMsg, ok := msg.(*types.DataReplyMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be dataReply)", msg)
		}
		n.waitTable.Lock()
		n.waitTable.table[dataReplyMsg.RequestID] <- *dataReplyMsg
		n.waitTable.Unlock()
		return nil
	}
}

func SearchRequestCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		srMsg, ok := msg.(*types.SearchRequestMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be searchRequest)", msg)
		}
		isNew := n.processedRequestIDs.Insert(srMsg.RequestID)
		if !isNew {
			return xerrors.Errorf("request %v already processed", srMsg.RequestID)
		}
		reg, err := regexp.Compile(srMsg.Pattern)
		if err != nil {
			return xerrors.Errorf("error compiling regexp: %v", err)
		}

		// search remote
		if srMsg.Budget >= 2 {
			err := ForwardSearch(n, srMsg.Budget-1, pkt, *srMsg)
			if err != nil {
				n.log.Error().Msgf("error forwarding search: %v", err)
			}
		}

		// search locally
		var infos []types.FileInfo
		infos = append(infos, n.FindLocalFileInfos(*reg)...)

		// reply to sender
		header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), srMsg.Origin)
		message := types.SearchReplyMessage{
			RequestID: srMsg.RequestID,
			Responses: infos,
		}
		errSend := sendMessage(n, header, message, pkt.Header.RelayedBy)
		if errSend != nil {
			return xerrors.Errorf("error sending message: %v", errSend)
		}
		return nil
	}
}

func SearchReplyCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		searchReplyMsg, ok := msg.(*types.SearchReplyMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be searchReply)", msg)
		}
		for _, info := range searchReplyMsg.Responses {
			err := n.Tag(info.Name, info.Metahash)
			if err != nil {
				continue
			}
			n.UpdateCatalog(info.Metahash, pkt.Header.Source)
			for _, c := range info.Chunks {
				if c == nil {
					continue
				}
				n.UpdateCatalog(string(c), pkt.Header.Source)
			}
		}
		err := n.multiRequestTable.AddReply(*searchReplyMsg, n)
		if err != nil {
			return xerrors.Errorf("error adding search reply: %v", err)
		}
		return nil
	}
}

//////////////////// Paxos ////////////////////

func PaxosPrepareCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		n.log.Debug().Msgf("%-15s: processing paxos prepare callback from %v", n.conf.Socket.GetAddress(), pkt.Header.Source)
		callbackMsg, ok := msg.(*types.PaxosPrepareMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be PaxosPrepareMessage)", msg)
		}

		n.paxos.Lock() // LOCK
		tlcStep := n.addStepIfNotExists(callbackMsg.Step)
		if callbackMsg.Step != n.paxos.tlc || !n.paxos.updateMaxID(callbackMsg.ID, tlcStep) {
			n.paxos.Unlock() // UNLOCK
			return nil
		}

		// respond with private promise message broadcast
		promiseMsg := types.PaxosPromiseMessage{ID: callbackMsg.ID, Step: callbackMsg.Step}
		if tlcStep.acceptedVal != nil {
			promiseMsg.AcceptedID = tlcStep.acceptedID
			promiseMsg.AcceptedValue = tlcStep.acceptedVal
		}
		n.paxos.Unlock() // UNLOCK
		promiseTMsg, errPromiseMarshal := n.conf.MessageRegistry.MarshalMessage(&promiseMsg)
		if errPromiseMarshal != nil {
			return xerrors.Errorf("error marshalling promise: %v", errPromiseMarshal)
		}
		privateMsg := types.PrivateMessage{
			Recipients: map[string]struct{}{callbackMsg.Source: struct{}{}},
			Msg:        &promiseTMsg,
		}
		privateTMsg, errPrivateMarshal := n.conf.MessageRegistry.MarshalMessage(&privateMsg)
		if errPrivateMarshal != nil {
			return xerrors.Errorf("error marshalling private: %v", errPrivateMarshal)
		}

		err := n.Broadcast(privateTMsg)
		if err != nil {
			n.log.Error().Msgf("error broadcasting private promise message: %v", err)
		}

		return nil
	}
}

func PaxosProposeCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		callbackMsg, ok := msg.(*types.PaxosProposeMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be PaxosProposeMessage)", msg)
		}

		// ignore message
		n.paxos.Lock() // LOCK
		tlcStep := n.addStepIfNotExists(callbackMsg.Step)
		if callbackMsg.Step != n.paxos.tlc || callbackMsg.ID != tlcStep.maxID || tlcStep.acceptedVal != nil {
			n.paxos.Unlock() // UNLOCK
			return nil
		}
		n.paxos.Unlock() // UNLOCK

		// respond with accept message broadcast
		acceptMsg := types.PaxosAcceptMessage{ID: callbackMsg.ID, Step: callbackMsg.Step, Value: callbackMsg.Value}
		acceptTMsg, errAcceptMarshal := n.conf.MessageRegistry.MarshalMessage(&acceptMsg)
		if errAcceptMarshal != nil {
			return xerrors.Errorf("error marshalling accept: %v", errAcceptMarshal)
		}

		err := n.Broadcast(acceptTMsg)
		if err != nil {
			n.log.Error().Msgf("error broadcasting accept message %v", err)
		}

		// update local accepted value
		n.paxos.Lock() // LOCK
		tlcStep.acceptedID = callbackMsg.ID
		tlcStep.acceptedVal = &callbackMsg.Value
		n.paxos.Unlock() // UNLOCK

		return nil
	}
}

func PaxosPromiseCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		callbackMsg, ok := msg.(*types.PaxosPromiseMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be PaxosProposeMessage)", msg)
		}

		n.paxos.Lock() // LOCK
		isMyID := callbackMsg.ID%n.conf.TotalPeers == n.conf.PaxosID%n.conf.TotalPeers
		if callbackMsg.Step != n.paxos.tlc || (isMyID && n.paxos.proposerState != Phase1) {
			n.paxos.Unlock() // UNLOCK
			return nil
		}

		tlcStep := n.addStepIfNotExists(callbackMsg.Step)
		tlcStep.promiseCount++
		if int(tlcStep.promiseCount) >= int(n.paxos.threshold) {
			n.log.Info().Msgf("reached promises threshold")
			n.paxos.promiseNotify <- struct{}{}
			n.paxos.setState(Phase2)
			n.paxos.Unlock() // UNLOCK
		} else {
			n.paxos.Unlock() // UNLOCK
		}
		return nil
	}
}

func PaxosAcceptCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		callbackMsg, ok := msg.(*types.PaxosAcceptMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be PaxosAcceptMessage)", msg)
		}
		n.paxos.Lock() // LOCK
		isMyID := callbackMsg.ID%n.conf.TotalPeers == n.conf.PaxosID%n.conf.TotalPeers
		if callbackMsg.Step != n.paxos.tlc || (isMyID && n.paxos.proposerState != Phase2) {
			n.paxos.Unlock() // UNLOCK
			return nil
		}
		reachedThresh := n.addAcceptAndCheckThresh(callbackMsg)
		if reachedThresh {
			if n.paxos.proposerState == Phase2 && callbackMsg.ID%n.conf.TotalPeers == n.conf.PaxosID%n.conf.TotalPeers {
				n.paxos.acceptsNotify <- &callbackMsg.Value
				n.paxos.setState(TLC)
				n.paxos.Unlock() // UNLOCK
			} else {
				n.paxos.Unlock() // UNLOCK
			}
			err := n.createAddSendNewTlc(&callbackMsg.Value, callbackMsg.Step)
			if err != nil {
				return xerrors.Errorf("error adding tlc step: %v", err)
			}
		} else {
			n.paxos.Unlock() // UNLOCK
		}

		return nil
	}
}

func TLCMessageCallback(n *node) func(msg types.Message, pkt transport.Packet) error {
	return func(msg types.Message, pkt transport.Packet) error {
		n.log.Debug().Msgf("%-15s: processing paxos tlc callback from %v", n.conf.Socket.GetAddress(), pkt.Header.Source)
		callbackMsg, ok := msg.(*types.TLCMessage)
		if !ok {
			return xerrors.Errorf("wrong message type %T (should be TLCMessage)", msg)
		}
		n.paxos.Lock() // LOCK
		if callbackMsg.Step < n.paxos.tlc {
			n.paxos.Unlock() // UNLOCK
			return nil
		}
		n.paxos.Unlock() // UNLOCK

		go func() {
			err := n.processTlcMessage(callbackMsg, &pkt)
			if err != nil {
				n.log.Error().Msgf("error processing tlc: %v", err)
			}
		}()
		return nil
	}
}

//////////////////// Helper Functions ////////////////////

type DecodedStatusMessage struct {
	remoteHasNewRumors bool
	newLocalRumors     []types.Rumor
}

func decodeStatusMessage(n *node, statusMsg types.StatusMessage) (DecodedStatusMessage, error) {
	var decodedMsg DecodedStatusMessage

	for k, v := range statusMsg {
		seq := n.rumorStorage.getVal(k)
		if seq < v {
			decodedMsg.remoteHasNewRumors = true
			break
		}
	}

	localStatus := n.rumorStorage.CopyStatusMessage()

	for k, v := range localStatus {
		seq, ok := statusMsg[k]
		if !ok {
			seq = 0
		}
		if seq < v {
			rumors, errRumors := n.rumorStorage.getRumorsFrom(k, seq+1)
			if errRumors != nil {
				return DecodedStatusMessage{}, errRumors
			}
			decodedMsg.newLocalRumors = append(decodedMsg.newLocalRumors, rumors...)
		}
	}
	return decodedMsg, nil
}

func sendMessage(n *node, header transport.Header, msg types.Message, dest string) error {
	tMsg, err := n.conf.MessageRegistry.MarshalMessage(msg)
	if err != nil {
		return xerrors.Errorf("error marshalling msg: %v", err)
	}
	pkt := transport.Packet{
		Header: &header,
		Msg:    &tMsg,
	}
	err = n.conf.Socket.Send(dest, pkt, time.Second)
	if err != nil {
		return xerrors.Errorf("error sending message: %v", err)
	}
	return nil
}

func sendAck(n *node, pkt *transport.Packet) error {
	ackHeader := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), pkt.Header.Source)
	ackMsg := types.AckMessage{AckedPacketID: pkt.Header.PacketID, Status: n.rumorStorage.CopyStatusMessage()}
	ackTMsg, errAckMarshal := n.conf.MessageRegistry.MarshalMessage(&ackMsg)
	if errAckMarshal != nil {
		return xerrors.Errorf("error marshalling ack: %v", errAckMarshal)
	}
	ackPkt := transport.Packet{Header: &ackHeader, Msg: &ackTMsg}
	errAck := n.conf.Socket.Send(pkt.Header.Source, ackPkt, time.Second)
	if errAck != nil {
		return xerrors.Errorf("error sending ack: %v", errAck)
	}
	return nil
}

func sendStatusWithProbToRandNeigh(n *node, decodedMsg *DecodedStatusMessage, pkt *transport.Packet) error {
	if len(decodedMsg.newLocalRumors) == 0 && !decodedMsg.remoteHasNewRumors {
		if rand.Float64() >= n.conf.ContinueMongering {
			return nil
		}
		_, errSendNew := n.SendStatusToRandomNeighbour(pkt.Header.Source)
		if errSendNew != nil {
			return errSendNew
		}
		// n.log.Debug().Msgf("%-15s: continue mongoring to %v", n.conf.Socket.GetAddress(), neigh)
	}
	return nil
}

func sendRumorsToRandomAndWaitForAck(n *node, pkt transport.Packet) {
	neighAddr, ok := n.routingTable.sampleRandomNeighbour(pkt.Header.Source, n)
	if !ok {
		// n.log.Warn().Msgf("%-15s: not able to sample random neighbour", n.conf.Socket.GetAddress())
		return
	}
	for ok {
		header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), neighAddr)
		pkt = transport.Packet{Header: &header, Msg: pkt.Msg}
		pkt.Header.Destination = neighAddr
		pkt.Header.RelayedBy = n.conf.Socket.GetAddress()
		errSend := n.conf.Socket.Send(neighAddr, pkt, time.Second*1)
		if errSend != nil {
			n.log.Warn().Msgf("error sending packet: %v", errSend)
		}

		err := AddAckWaitEntry(n, pkt.Header.PacketID)
		if err != nil {
			n.log.Warn().Msgf("error adding ack wait entry: %v", err.Error())
			break
		}

		if n.conf.AckTimeout == 0 {
			// infinite timeout
			break
		}
		time.Sleep(n.conf.AckTimeout)

		val, ok := GetAckWaitEntry(n, pkt.Header.PacketID)
		if !ok {
			break
		}
		if val == 0 {
			// ack was not received
			neighAddr, ok = n.routingTable.sampleRandomNeighbour(neighAddr, n)
			if !ok {
				n.log.Warn().Msgf("%-15s: error sampling random neighbour: %v", n.conf.Socket.GetAddress(), neighAddr)
			}
			// n.log.Warn().Msgf("%-15s: forward to random neigh %v", n.conf.Socket.GetAddress(), neighAddr)
			continue
		}

		// ack was received
		RemoveAckWaitEntry(n, pkt.Header.PacketID)
		break
	}
}

func ForwardSearch(n *node, newBudget uint, pkt transport.Packet, srMsg types.SearchRequestMessage) error {
	neighbours, distribution, ok := n.ShuffleNeighbours(newBudget, pkt.Header.RelayedBy)
	if !ok {
		return nil
	}
	for i := 0; i < len(neighbours); i++ {
		subBudget := distribution[i]
		if subBudget == 0 {
			return nil
		}
		header := transport.NewHeader(n.conf.Socket.GetAddress(), n.conf.Socket.GetAddress(), neighbours[i])
		srMsg.Budget = subBudget
		tMsg, errMsg := n.conf.MessageRegistry.MarshalMessage(srMsg)
		if errMsg != nil {
			return xerrors.Errorf("error marshalling msg: %v", errMsg)
		}
		pkt := transport.Packet{Header: &header, Msg: &tMsg}
		err := n.conf.Socket.Send(neighbours[i], pkt, time.Second)
		if err != nil {
			return xerrors.Errorf("error forwarding search request: %v", err)
		}
	}
	return nil
}
