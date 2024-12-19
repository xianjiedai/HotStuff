package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
	"go.dedis.ch/cs438/transport/udp"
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

	// consensus has reached
	require.Less(t, hs.View(3), nodes[0].GetSyncView())
	require.Less(t, hs.View(3), nodes[1].GetSyncView())
	require.Less(t, hs.View(3), nodes[2].GetSyncView())

	n1Blocks := nodes[0].GetCommittedBlocks()
	n2Blocks := nodes[1].GetCommittedBlocks()
	n3Blocks := nodes[2].GetCommittedBlocks()

	// should have committed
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
	time.Sleep(time.Second * 10)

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
	//t.Logf("------------CONNECTION OF NEW NODE-----------------")
	nodes[2].AddPeer(nodes[0].GetAddr())

	time.Sleep(10 * time.Second)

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
//
//

func Test_Hotstuff_Integration_Simple_Consensus(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node1 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithAutostart(false), z.WithHotstuffMaxMessages(1))
	defer node1.Stop()
	node2 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(1))
	defer node2.Stop()

	node1.AddPeer(node2.GetAddr())
	node2.AddPeer(node1.GetAddr())

	node1.Start()

	time.Sleep(time.Second)

	// > node1 must have sent
	//
	//   - Rumor(1):Propose
	//   - Rumor(2):Private:Vote

	// > node2 must have sent
	//
	//   - Rumor(1):Private:Vote
	//   - Rumor(2):Propose2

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

	// see that both comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 0, len(n1Blocks))
	require.Equal(t, 0, len(n2Blocks))
}

// For 2 Chain Consensus it is not possible to execute a command with only two proposals
func Test_Hotstuff2_Integration_Zero_Commit(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node1 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithAutostart(false), z.WithHotstuffMaxMessages(1))
	defer node1.Stop()
	node2 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(1))
	defer node2.Stop()

	node1.AddPeer(node2.GetAddr())
	node2.AddPeer(node1.GetAddr())

	node1.Start()

	time.Sleep(time.Second)

	// Both have to have exactly one block comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 0, len(n1Blocks))
	require.Equal(t, 0, len(n2Blocks))
}

// But it is possible to commit with 3 proposal messages with 2 Hotstuff
func Test_Hotstuff2_Integration_One_Commit(t *testing.T) {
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

	// Both have to have exactly one block comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 1, len(n1Blocks))
	require.Equal(t, 1, len(n2Blocks))

	require.Equal(t, n1Blocks[0].Hash(), n2Blocks[0].Hash())
}

// For 3 Chain Consensus it is not possible to execute a command with only three proposals

func Test_Hotstuff_Integration_Zero_Commit(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node1 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithAutostart(false), z.WithHotstuffMaxMessages(2))
	defer node1.Stop()
	node2 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(1))
	defer node2.Stop()

	node1.AddPeer(node2.GetAddr())
	node2.AddPeer(node1.GetAddr())

	node1.Start()

	time.Sleep(2 * time.Second)

	// Both have to have exactly one block comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 0, len(n1Blocks))
	require.Equal(t, 0, len(n2Blocks))
}

// Now we run with a total of 4 blocks -> three are in the blockchain when the 4th proposal comes -> EXECUTE
func Test_Hotstuff_Integration_One_Commit(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	node1 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithAutostart(false), z.WithHotstuffMaxMessages(2))
	defer node1.Stop()
	node2 := z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAntiEntropy(0), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(2))
	defer node2.Stop()

	node1.AddPeer(node2.GetAddr())
	node2.AddPeer(node1.GetAddr())

	node1.Start()

	time.Sleep(2 * time.Second)

	// Both have to have exactly one block comitted
	n1Blocks := node1.GetCommittedBlocks()
	n2Blocks := node2.GetCommittedBlocks()

	require.Equal(t, 1, len(n1Blocks))
	require.Equal(t, 1, len(n2Blocks))

	require.Equal(t, n1Blocks[0].Hash(), n2Blocks[0].Hash())
}

// Stress Test with multiple nodes each proposing multiple messages
func Test_Hotstuff_Integration_Consensus_Stress_Test(t *testing.T) {
	numMessages := 4
	numNodes := 4

	transp := channel.NewTransport()

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, studentFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(500*time.Millisecond), z.WithHeartbeat(0), z.WithHotstuffMaxMessages(numMessages), z.WithHotstuffNetworkDelay(200*time.Millisecond))
		defer nodes[i].Stop()
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	time.Sleep(20 * time.Second)

	for _, node := range nodes {
		blocks := node.GetBlockChain()
		require.Equal(t, numMessages*numNodes+1, len(blocks))
		committedBlocks := node.GetCommittedBlocks()
		// the last three blocks cannot be commited -> -3
		require.Equal(t, numMessages*numNodes-3, len(committedBlocks))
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
	t.Log("First node crashed")
	// Now one node crashes -> it is still possible to
	nodes[numNodes-1].Stop()

	time.Sleep(8 * time.Second)

	t.Log("Second node crashed")
	// Second node crashes -> no consensus is possible anymore. Just forwarding of already received messages.
	nodes[numNodes-2].Stop()

	time.Sleep(6 * time.Second)

	// it is possible that the remaining two correct nodes have different
	//number of committed blocks
	//because one may receive or form a new QC while the other doesn't
	/*
		before the second node-crash accident, a leader X of a round M has formed a QC
		and broadcast a new proposal containing QC of M. Then it crashes.
		Only one of remaining correct node received the proposal
		while the other correct node never receive the msg
		because of anti-antropy mechanism which sends status to a random neighbor
		and that neighbor could be the crashed nodes.
		Since the heartbeat mechanism doesn't handle node crash cases
		(routing table entry of crashed node is not deleted)
	*/
	minLen := 0
	for ind, node := range nodes {
		// we dont check commited messages for crashed nodes
		if ind >= numNodes-2 {
			break
		}
		blocks := node.GetCommittedBlocks()
		if minLen == 0 || minLen > len(blocks) {
			minLen = len(blocks)
		}
	}
	lastHash := hs.Hash{}
	for ind, node := range nodes {
		// we dont check commited messages for crashed nodes
		if ind >= numNodes-2 {
			break
		}

		blocks := node.GetCommittedBlocks()
		require.LessOrEqual(t, 1, len(blocks))
		lastBlock := blocks[minLen-1]
		if lastHash == (hs.Hash{}) {
			lastHash = lastBlock.Hash()
		}
		require.Equal(t, lastHash, lastBlock.Hash())
	}
}

func Test_Hotstuff_Node_Churn(t *testing.T) {
	runHotstuffNodeChurn_1nodeLeavesAndReenters(t)
	runHotstuffNodeChurn_2nodesLeaveAndReenter(t)
}

// We have 4 nodes in the network.
// They run for 10 seconds and should commit at least 10 blocks. (actual number exceeds 10 commits by far)
// One node stops. And reenters after 2 seconds.
// During this 2 seconds the blocks should commit at least 1 block. Hotstuff can still proceed.
// In the 10 seconds after node reentered, the nodes should commit at least 10 blocks. (actual number exceeds 10 by far)
func runHotstuffNodeChurn_1nodeLeavesAndReenters(t *testing.T) {
	transp := udp.NewUDP()
	goodTime := time.Second * 10
	churnTime := time.Second * 2
	numNodes := 4

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf,
			z.WithAntiEntropy(time.Second), z.WithAutostart(false),
			z.WithHotstuffViewTimeout(500*time.Millisecond), z.WithHotstuffNetworkDelay(time.Millisecond*100))
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	prevCommits := 0
	time.Sleep(goodTime)

	newCommits := len(nodes[len(nodes)-1].GetCommittedBlocks())
	t.Logf("running nodes: 4, stopped nodes: 0, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, goodTime.Seconds())
	require.Greater(t, newCommits-prevCommits, 0)
	prevCommits = newCommits

	// pause
	nodes[0].Stop()
	time.Sleep(churnTime)

	newCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	t.Logf("running nodes: 3, stopped nodes: 1, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, churnTime.Seconds())
	require.Greater(t, newCommits-prevCommits, 0)
	prevCommits = newCommits

	// resume
	err := nodes[0].Start()
	if err != nil {
		t.Log(err)
	}

	time.Sleep(goodTime)

	newCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	require.Greater(t, newCommits-prevCommits, 0)
	t.Logf("running nodes: 4, stopped nodes: 0, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, goodTime.Seconds())

	for _, n := range nodes {
		n.Stop()
	}
}

// There are 4 nodes in the network.
// They run for 10 seconds and should commit at least 10 blocks. (actual number exceeds 10 commits by far)
// One node stops.
// In the following 2 seconds at least 1 block must be committed (hotstuff is still proceeding)
// Another node stops.
// In the following 2 seconds no block can be committed (no quorum (2f-1) of nodes running)
// Both nodes restart again.
// In the following 10 seconds the nodes should commit at least 10 blocks. (actual number exceeds 10 by far)
func runHotstuffNodeChurn_2nodesLeaveAndReenter(t *testing.T) (int, time.Duration) {
	transp := udp.NewUDP()
	goodTime := time.Second * 10
	churnTime := time.Second * 2
	numNodes := 4

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf,
			z.WithAntiEntropy(time.Second), z.WithAutostart(false),
			z.WithHotstuffViewTimeout(500*time.Millisecond), z.WithHotstuffNetworkDelay(time.Millisecond*100))
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	prevCommits := 0
	time.Sleep(goodTime)

	newCommits := len(nodes[len(nodes)-1].GetCommittedBlocks())
	t.Logf("running nodes: 4, stopped nodes: 0, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, goodTime.Seconds())
	require.Greater(t, newCommits-prevCommits, 10)
	prevCommits = newCommits

	// pause node 1
	nodes[0].Stop()
	time.Sleep(churnTime)
	newCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	t.Logf("running nodes: 3, stopped nodes: 1, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, churnTime.Seconds())
	require.Greater(t, newCommits-prevCommits, 0)
	prevCommits = newCommits

	// pause node 2
	nodes[1].Stop()
	time.Sleep(time.Millisecond * 100) // wait for node to stop
	prevCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	time.Sleep(churnTime)
	newCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	t.Logf("running nodes: 2, stopped nodes: 2, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, churnTime.Seconds())
	require.Equal(t, newCommits-prevCommits, 0)
	prevCommits = newCommits

	// resume both nodes
	err := nodes[0].Start()
	if err != nil {
		t.Log(err)
	}
	err = nodes[1].Start()
	if err != nil {
		t.Log(err)
	}

	time.Sleep(goodTime)

	newCommits = len(nodes[len(nodes)-1].GetCommittedBlocks())
	require.Greater(t, newCommits-prevCommits, 0)
	t.Logf("running nodes: 4, stopped nodes: 0, committed blocks: %v [in last %v seconds]", newCommits-prevCommits, goodTime.Seconds())

	for _, n := range nodes {
		n.Stop()
	}

	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}

func Test_Hotstuff_Byzantine(t *testing.T) {
	runHotstuffByzantine_1nodeDoesNotPropose(t)
	runHotstuffByzantine_1nodeIsForking(t)
}

// There are 4 nodes in the network.
// One of them is byzantine and does never propose.
// Hotstuff still needs to make progress.
// Max proposals for the nodes is set to 2.
// By the end of the test, a node must have 3 committed blocks.
// Reason: 3 * 2 valid proposals (minus 3, because this is 3-chain hotstuff)
func runHotstuffByzantine_1nodeDoesNotPropose(t *testing.T) (int, time.Duration) {
	transp := udp.NewUDP()
	numNodes := 4

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes-1; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf,
			z.WithAntiEntropy(time.Second), z.WithAutostart(false), z.WithHotstuffMaxMessages(2),
			z.WithHotstuffViewTimeout(500*time.Millisecond))
	}

	// byzantine node
	nodes[3] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", 3, hotstuffConf,
		z.WithAntiEntropy(time.Second), z.WithAutostart(false), z.WithHotstuffViewTimeout(500*time.Millisecond),
		z.WithHotstuffMaxMessages(2), z.WithKeepQuiet(true))

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	time.Sleep(time.Second * 3)

	for _, n := range nodes {
		n.Stop()
	}

	require.Equal(t, 3, len(nodes[0].GetCommittedBlocks()))
	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}

// There are 4 nodes in the network.
// One of them is byzantine and proposes always a fork. (Hash of parent of parent)
// Hotstuff still needs to make progress.
// Max proposals for the nodes is set to 2.
// By the end of the test, hotstuff a node must have 3 committed blocks.
// Reason: 3 * 2 valid proposals (minus 3, because this is 3-chain hotstuff)
func runHotstuffByzantine_1nodeIsForking(t *testing.T) (int, time.Duration) {
	transp := udp.NewUDP()
	numNodes := 4

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes-1; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf,
			z.WithAntiEntropy(time.Second), z.WithAutostart(false), z.WithHotstuffMaxMessages(2),
			z.WithHotstuffViewTimeout(500*time.Millisecond))
	}

	// byzantine node
	nodes[3] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", 3, hotstuffConf,
		z.WithAntiEntropy(time.Second), z.WithAutostart(false), z.WithHotstuffViewTimeout(500*time.Millisecond),
		z.WithTryFork(true), z.WithHotstuffMaxMessages(2))

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	time.Sleep(time.Second * 3)

	for _, n := range nodes {
		n.Stop()
	}

	require.Equal(t, 3, len(nodes[0].GetCommittedBlocks()))
	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}
