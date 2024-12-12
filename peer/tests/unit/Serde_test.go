package unit

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/serde"
	"go.dedis.ch/cs438/transport/channel"
)

func Test_Serde_ProposeMsg(t *testing.T) {

	// to serialized msg
	transp := channel.NewTransport()
	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	qc, err := follower.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)
	block := hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(0))
	proposeMsg := hs.ProposeMsg{
		ID: hs.ID(3),
		Block: block,
		AggregateQC: nil,
	}
	serdeProposeMsg, err := serde.SerializeProposeMsg(proposeMsg)
	require.NoError(t, err)

	// json marshal, unmarshal
	serialized, err := json.Marshal(serdeProposeMsg)
	require.NoError(t, err)
	var serdeProposeMsgRecover hs.SerdeProposeMsg
	json.Unmarshal(serialized, &serdeProposeMsgRecover)

	// to deserialized msg
	deserdeProposeMsg := serde.DeserializeProposeMsg(serdeProposeMsgRecover)

	require.Equal(t, proposeMsg.ID, deserdeProposeMsg.ID)
	require.Equal(t, proposeMsg.Block.Command(), deserdeProposeMsg.Block.Command())
	require.Equal(t, proposeMsg.Block.QuorumCert().BlockHash(), deserdeProposeMsg.Block.QuorumCert().BlockHash())
	require.Equal(t, proposeMsg.AggregateQC, deserdeProposeMsg.AggregateQC)
	require.Nil(t, deserdeProposeMsg.AggregateQC)
}



func Test_Serde_VoteMsg(t *testing.T) {

	// to serialized msg
	transp := channel.NewTransport()
	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	qc, err := follower.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)
	block := hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(0))
	cert, err := follower.CreatePartialCert(block)
	require.NoError(t, err)

	voteMsg := hs.VoteMsg{
		ID: hs.ID(3),
		PartialCert: cert,
		Deferred: false,
	}
	serdeVoteMsg, err := serde.SerializeVoteMsg(voteMsg)
	require.NoError(t, err) // TODO: This one gives an error

	// json marshal, unmarshal
	serialized, err := json.Marshal(serdeVoteMsg)
	require.NoError(t, err)
	var serdeVoteMsgRecover hs.SerdeVoteMsg
	json.Unmarshal(serialized, &serdeVoteMsgRecover)

	// to deserialized msg
	deserdeVoteMsg := serde.DeserializeVoteMsg(serdeVoteMsgRecover)

	require.Equal(t, voteMsg.ID, deserdeVoteMsg.ID)
	require.Equal(t, voteMsg.Deferred, deserdeVoteMsg.Deferred)
	require.Equal(t, voteMsg.PartialCert.BlockHash(), deserdeVoteMsg.PartialCert.BlockHash())
	require.Equal(t, voteMsg.PartialCert.Signer(), deserdeVoteMsg.PartialCert.Signer())
	require.Equal(t, voteMsg.PartialCert.Signature().ToBytes(), deserdeVoteMsg.PartialCert.Signature().ToBytes())
}


func Test_Serde_TimeoutMsg(t *testing.T) {

	// to serialized msg
	transp := channel.NewTransport()
	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	
	sig, err := node.Peer.SignMsg(hs.View(4).ToBytes())
	require.NoError(t, err)

	sig2, err := node.Peer.SignMsg(hs.View(6).ToBytes())
	require.NoError(t, err)
	timeoutMsg := hs.TimeoutMsg{
		ID:            hs.ID(3),
		View:          hs.View(4),
		SyncInfo:      hs.NewSyncInfo().WithQC(node.GetSyncHighQC()),
		ViewSignature: sig,
		MsgSignature:  sig2,
	}
	
	serdeTimeoutMsg, err := serde.SerializeTimeoutMsg(timeoutMsg)
	require.NoError(t, err) //TODO there is an error
	// json marshal, unmarshal
	serialized, err := json.Marshal(serdeTimeoutMsg)
	require.NoError(t, err)
	var serdeTimeoutMsgRecover hs.SerdeTimeoutMsg
	json.Unmarshal(serialized, &serdeTimeoutMsgRecover)

	// to deserialized msg
	deserdeTimeoutMsg := serde.DeserializeTimeoutMsg(serdeTimeoutMsgRecover)

	require.Equal(t, timeoutMsg.ID, deserdeTimeoutMsg.ID)
	require.Equal(t, timeoutMsg.MsgSignature.ToBytes(), deserdeTimeoutMsg.MsgSignature.ToBytes())
	require.Equal(t, timeoutMsg.SyncInfo.String(), deserdeTimeoutMsg.SyncInfo.String())
	require.Equal(t, timeoutMsg.View, deserdeTimeoutMsg.View)
	require.Equal(t, timeoutMsg.ViewSignature.ToBytes(), deserdeTimeoutMsg.ViewSignature.ToBytes())
}


func Test_Serde_NewViewMsg(t *testing.T) {

	// to serialized msg
	transp := channel.NewTransport()
	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	
	newViewMsp := hs.NewViewMsg{
		ID:            hs.ID(3),
		SyncInfo:      hs.NewSyncInfo().WithQC(node.GetSyncHighQC()).WithTC(node.GetSyncHighTC()),
	}
	
	serdeNewViewMsg, err := serde.SerializeNewViewMsg(newViewMsp)
	require.NoError(t, err) //TODO there is an error
	// json marshal, unmarshal
	serialized, err := json.Marshal(serdeNewViewMsg)
	require.NoError(t, err)
	var serdeNewViewMsgRecover hs.SerdeNewViewMsg
	json.Unmarshal(serialized, &serdeNewViewMsgRecover)

	// to deserialized msg
	deserdeNewViewMsg := serde.DeserializeNewViewMsg(serdeNewViewMsgRecover)


	mAQ, ok := newViewMsp.SyncInfo.AggQC()
	require.Equal(t, false, ok)
	mQC, _ := newViewMsp.SyncInfo.QC()
	mTC, _ := newViewMsp.SyncInfo.TC()

	dAQ, ok := deserdeNewViewMsg.SyncInfo.AggQC()
	require.Equal(t, false, ok)
	dQC, _ := deserdeNewViewMsg.SyncInfo.QC()
	dTC, _ := deserdeNewViewMsg.SyncInfo.TC()


	require.Equal(t, newViewMsp.ID, deserdeNewViewMsg.ID)
	require.Equal(t, mAQ, dAQ)
	require.Equal(t, mQC.BlockHash(), dQC.BlockHash())
	require.Equal(t, mTC.String(), dTC.String())
}