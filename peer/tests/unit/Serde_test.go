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
	block := hs.NewBlock(hs.GetGenesis().Parent(), qc, "TEST_CMD", hs.View(1), hs.ID(0))
	proposeMsg := hs.ProposeMsg {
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
	deserdeProposeMsg, err := serde.DeserializeProposeMsg(serdeProposeMsgRecover)
	require.NoError(t, err)

	require.Equal(t, proposeMsg.ID, deserdeProposeMsg.ID)
	require.Equal(t, proposeMsg.Block.Command(), deserdeProposeMsg.Block.Command())
	require.Equal(t, proposeMsg.Block.QuorumCert().BlockHash(), deserdeProposeMsg.Block.QuorumCert().BlockHash())
}
