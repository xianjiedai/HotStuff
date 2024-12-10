package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/transport/channel"
)


func Test_Hotstuff_SendProposeMsg(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 2
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
	}

	node1 := nodes[0]
	node2 := nodes[1]

	node1.AddPeer(node2.GetAddr())
	node1.SetHSCommand("TESTCMD")

	node1.Start()
	defer node1.Stop()
	node2.Start()
	defer node2.Stop()

	time.Sleep(time.Second)
	
	n1Outs := node1.GetOuts()
	n2Outs := node2.GetOuts()


	time.Sleep(time.Second)

	require.Equal(t, 0, len(n2Outs))
	
	require.Equal(t, 1, len(n1Outs))
	rumor := z.GetRumor(t, n1Outs[0].Msg)
	require.Equal(t, 1, len(rumor.Rumors))
	propose := z.GetHSPropose(t, rumor.Rumors[0].Msg)
	require.Equal(t, propose.ID, hs.ID(0))
	require.Equal(t, propose.Block.Parent(), hs.GetGenesis().Hash())


	// TODO check if node1 has sent message
}


// TODO implement other unit tests
