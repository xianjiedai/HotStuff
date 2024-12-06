package unit

import (
	"testing"
	"time"

	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/transport/channel"
)


func Test_Hotstuff_SendMSG(t *testing.T) {
	transp := channel.NewTransport()

	
	nrNodes := 2
	nodes := make([]z.TestNode, 0, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf)
		defer nodes[i].Stop()
	}

	node1 := nodes[0]
	node2 := nodes[1]

	node1.AddPeer(node2.GetAddr())

	node1.SetHSCommand("TESTCMD")

	time.Sleep(time.Second)

	// TODO check if node1 has sent message
}


// TODO implement other unit tests