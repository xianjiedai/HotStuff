package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/transport/channel"
)

func Test_Hotstuff_Integration_Dummy_Consensus(t *testing.T) {
	transp := channel.NewTransport()

	// Note: we are setting the antientropy on each peer to make sure all rumors
	// are spread among peers.

	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, 4)
	for i := 0; i < nrNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Second))
		defer nodes[i].Stop()
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	time.Sleep(time.Second * 5)

	// consensus was reached
	require.Less(t, hs.View(3), nodes[0].GetSyncView())
	require.Less(t, hs.View(3), nodes[1].GetSyncView())
	require.Less(t, hs.View(3), nodes[2].GetSyncView())

	n1Blocks := nodes[0].GetCommittedBlocks()
	n2Blocks := nodes[1].GetCommittedBlocks()
	n3Blocks := nodes[2].GetCommittedBlocks()

	// wrong requirement
	require.LessOrEqual(t, 3, len(n1Blocks))
	require.LessOrEqual(t, 3, len(n2Blocks))
	require.LessOrEqual(t, 3, len(n3Blocks))

}

// If there are 2 connected nodes the Threashold is 3, then there is no chance a consensus is reached. We then add a
// third node and a consensus should eventually be reached and name stores
// updated.
func Test_Hotstuff_Integration_Eventual_Consensus(t *testing.T) {
	transp := channel.NewTransport()

	// Note: we are setting the antientropy on each peer to make sure all rumors
	// are spread among peers.

	nrNodes := 3
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, 4)
	for i := 0; i < 2; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Second))
		defer nodes[i].Stop()
	}

	nodes[2] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 2, hotstuffConf, z.WithAntiEntropy(time.Second), z.WithHeartbeat(time.Hour))
	defer nodes[2].Stop()

	nodes[0].AddPeer(nodes[1].GetAddr())
	nodes[1].AddPeer(nodes[0].GetAddr())

	// wait for long enough time to verify no view advance
	time.Sleep(time.Second * 12)

	// consensus cannot be reached and there is no quorum to change the view
	require.Equal(t, hs.View(1), nodes[0].GetSyncView())
	require.Equal(t, hs.View(1), nodes[1].GetSyncView())
	require.Equal(t, hs.View(1), nodes[2].GetSyncView())

	n1Blocks := nodes[0].GetCommittedBlocks()
	n2Blocks := nodes[1].GetCommittedBlocks()
	n3Blocks := nodes[2].GetCommittedBlocks()

	require.Equal(t, 0, len(n1Blocks))
	require.Equal(t, 0, len(n2Blocks))
	require.Equal(t, 0, len(n3Blocks))

	// > Add a new peer: with 3 peers a consensus can now be reached. Node3 has
	// the heartbeat so it will annonce itself to node1.
	t.Logf("------------CONNECTION OF NEW NODE-----------------")
	nodes[2].AddPeer(nodes[0].GetAddr())

	time.Sleep(time.Second * 5)

	// Now consensus should be reached

	n1Blocks = nodes[0].GetCommittedBlocks()
	n2Blocks = nodes[1].GetCommittedBlocks()
	n3Blocks = nodes[2].GetCommittedBlocks()

	require.LessOrEqual(t, 1, len(n1Blocks))
	require.LessOrEqual(t, 1, len(n2Blocks))
	require.LessOrEqual(t, 1, len(n3Blocks))

}

// Given the following topology using 2 chained:
//
//	A <-> B
//
// When A proposes a filename, then we are expecting the following message
// exchange:
//
//	A -> B: Propose (broadcast, i.e also processed locally by A)
//
//	A -> B: Vote (broadcast-private)
//	B -> B: Vote (broadcast-private)
//
//	B -> A: Propose2 (broadcast, i.e also processed locally by B)
//
//  --> A, B commits
//
//	B -> A: Vote2 (broadcast)
//	A -> A: Vote2 (broadcast)
//

func Test_Hotstuff_Integration_Simple_Consensus(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node1 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithAutostart(false), z.WithHotstuffMaxMessages(2), z.WithHotstuffUseTwoChain(true))
	defer node1.Stop()
	node2 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(1), z.WithHotstuffUseTwoChain(true))
	defer node2.Stop()

	node1.AddPeer(node2.GetAddr())
	node2.AddPeer(node1.GetAddr())

	node1.Start()

	time.Sleep(time.Second)

	// > node1 must have sent
	//
	//   - Rumor(1):Propose
	//   - Rumor(2):Private:Vote
	//   - Rumor(3):Private:Vote2

	// > node2 must have sent
	//
	//   - Rumor(1):Private:Vote
	//   - Rumor(2):Propose2
	//   - Rumor(3):Private:Vote2

	n1outs := node1.GetOuts()
	n2outs := node2.GetOuts()


	// 1>> Rumor(1):Propose

	msg, pkt := z.GetRumorWithSequence(t, n1outs, 1)
	require.NotNil(t, msg)

	require.Equal(t, node1.GetAddr(), pkt.Source)
	require.Equal(t, node1.GetAddr(), pkt.RelayedBy)

	propose := z.GetHSPropose(t, msg)
	block1 := propose.Block

	require.Equal(t, hs.ID(0), propose.ID)
	require.Equal(t, hs.View(1), propose.Block.View())
	require.Equal(t, hs.ID(0), propose.Block.Proposer())
	require.Equal(t, hs.GetGenesis().Hash(), propose.Block.Parent())
	require.NotEqual(t, nil, propose.Block.QuorumCert())
	require.NotEqual(t, nil, propose.AggregateQC)

	// 1>> Rumor(2):Private:Vote

	msg, pkt = z.GetRumorWithSequence(t, n1outs, 2)
	require.NotNil(t, msg)

	require.Equal(t, node1.GetAddr(), pkt.Source)
	require.Equal(t, node1.GetAddr(), pkt.RelayedBy)

	private := z.GetPrivate(t, msg)

	require.Len(t, private.Recipients, 1)
	// send to node2 -> ID(1)
	require.Contains(t, private.Recipients, "1")

	vote := z.GetHSVote(t, private.Msg)

	require.Equal(t, hs.ID(0), vote.ID)
	// require.Equal(t, hs.View(1), vote.View)
	require.NotEqual(t, nil, vote.PartialCert)
	cert, err := node1.CreatePartialCert(block1)
	require.NoError(t, err)
	require.Equal(t, cert.BlockHash(), vote.PartialCert.BlockHash())
	require.Equal(t, cert.Signer(), vote.PartialCert.Signer())

	// 2>> Rumor(1):Private:Vote
	msg, pkt = z.GetRumorWithSequence(t, n2outs, 1)
	require.NotNil(t, msg)

	require.Equal(t, node2.GetAddr(), pkt.Source)
	require.Equal(t, node2.GetAddr(), pkt.RelayedBy)

	private = z.GetPrivate(t, msg)

	require.Len(t, private.Recipients, 1)
	// send to node2 -> ID(1)
	require.Contains(t, private.Recipients, "1")

	vote = z.GetHSVote(t, private.Msg)

	require.Equal(t, hs.ID(1), vote.ID)
	// require.Equal(t, hs.View(1), vote.View)
	require.NotEqual(t, nil, vote.PartialCert)
	cert, err = node2.CreatePartialCert(block1)
	require.NoError(t, err)
	require.Equal(t, cert.BlockHash(), vote.PartialCert.BlockHash())
	require.Equal(t, cert.Signer(), vote.PartialCert.Signer())

	// 2>> Rumor(2):Propose2

	msg, pkt = z.GetRumorWithSequence(t, n2outs, 2)
	require.NotNil(t, msg)

	require.Equal(t, node2.GetAddr(), pkt.Source)
	require.Equal(t, node2.GetAddr(), pkt.RelayedBy)

	propose = z.GetHSPropose(t, msg)
	block2 := propose.Block

	require.Equal(t, hs.ID(1), propose.ID)
	require.Equal(t, hs.View(2), propose.Block.View())
	require.Equal(t, hs.ID(1), propose.Block.Proposer())
	require.Equal(t, block1.Hash(), block2.Parent())
	require.NotEqual(t, nil, propose.Block.QuorumCert())
	require.NotEqual(t, nil, propose.AggregateQC)

	// 2>> Rumor(3):Private:Vote2

	msg, pkt = z.GetRumorWithSequence(t, n2outs, 3)
	require.NotNil(t, msg)

	require.Equal(t, node2.GetAddr(), pkt.Source)
	require.Equal(t, node2.GetAddr(), pkt.RelayedBy)

	private = z.GetPrivate(t, msg)

	require.Len(t, private.Recipients, 1)
	// send to node1 -> ID(0)
	require.Contains(t, private.Recipients, "0")

	vote = z.GetHSVote(t, private.Msg)

	require.Equal(t, hs.ID(1), vote.ID)
	require.Equal(t, hs.View(1), vote.View)
	require.NotEqual(t, nil, vote.PartialCert)
	cert, err = node2.CreatePartialCert(block2)
	require.NoError(t, err)
	require.Equal(t, cert.BlockHash(), vote.PartialCert.BlockHash())
	require.Equal(t, cert.Signer(), vote.PartialCert.Signer())

	// 1>> Rumor(3):Private:Vote2

	msg, pkt = z.GetRumorWithSequence(t, n1outs, 3)
	require.NotNil(t, msg)

	require.Equal(t, node1.GetAddr(), pkt.Source)
	require.Equal(t, node1.GetAddr(), pkt.RelayedBy)
	private = z.GetPrivate(t, msg)

	// perhaps it is also a notice that we have a new view
	if private.Msg.Type == "SerdeNewViewMsg" {
		// we take the next rumor
		msg, pkt = z.GetRumorWithSequence(t, n1outs, 4)
		require.NotNil(t, msg)

		require.Equal(t, node1.GetAddr(), pkt.Source)
		require.Equal(t, node1.GetAddr(), pkt.RelayedBy)
		private = z.GetPrivate(t, msg)
	}

	require.Len(t, private.Recipients, 1)
	// send to node1 -> ID(0)
	require.Contains(t, private.Recipients, "0")

	vote = z.GetHSVote(t, private.Msg)

	require.Equal(t, hs.ID(0), vote.ID)
	// require.Equal(t, hs.View(1), vote.View)
	require.NotEqual(t, nil, vote.PartialCert)
	cert, err = node1.CreatePartialCert(block2)
	require.NoError(t, err)
	require.Equal(t, cert.BlockHash(), vote.PartialCert.BlockHash())
	require.Equal(t, cert.Signer(), vote.PartialCert.Signer())
	// see that both comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 1, len(n1Blocks))
	require.Equal(t, 1, len(n2Blocks))

	// the first block must be committed
	require.Equal(t, block1.Hash(), n1Blocks[0].Hash())
	require.Equal(t, block1.Hash(), n2Blocks[0].Hash())
}

// Stress Test with multiple nodes each proposing multiple messages
func Test_Hotstuff_Integration_Consensus_Stress_Test(t *testing.T) {
	numMessages := 5
	numNodes := 4

	transp := channel.NewTransport()

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(numMessages))
		defer nodes[i].Stop()
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	time.Sleep(time.Second * 20)

	for _, node := range nodes {
		blocks := node.GetCommittedBlocks()
		require.Equal(t, numMessages*numNodes, len(blocks))
	}
}

// Crash Fault
func Test_Hotstuff_Integration_Consensus_CrashFault(t *testing.T) {
	numMessages := 5
	numNodes := 4

	transp := channel.NewTransport()

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(numMessages))
		defer nodes[i].Stop()
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	time.Sleep(1 * time.Second)

	nodes[numNodes-1].Stop()

	time.Sleep(8 * time.Second)

	lastHash := hs.Hash{}
	for ind, node := range nodes {
		// we dont check commited messages for crashed node
		if ind >= numNodes-1 {
			break
		}

		blocks := node.GetCommittedBlocks()
		require.LessOrEqual(t, 1, len(blocks))
		lastBlock := blocks[len(blocks)-1]
		if lastHash == (hs.Hash{}) {
			lastHash = lastBlock.Hash()
		}
		require.Equal(t, lastHash, lastBlock.Hash())
	}
}
