package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/transport/channel"
)


func Test_Hotstuff_SendMSG(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 2
	nodes := make([]z.TestNode, 0, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf)
	}
	defer func() {
		for i := 0; i < nrNodes; i++ {
			nodes[i].Stop()
		}
	}()

	node1 := nodes[0]
	node2 := nodes[1]

	node1.AddPeer(node2.GetAddr())

	node1.SetHSCommand("TESTCMD")
	err := node1.TryPropose(hs.NewSyncInfo())
	require.NoError(t, err, "propose failed")

	time.Sleep(time.Second)

	// TODO check if node1 has sent message
}


// TODO implement other unit tests
