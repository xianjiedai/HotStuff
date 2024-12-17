package perf

import (
	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
	"testing"
	"time"
)

// Testing 4: Scenarios with nodes churn are tested
/*
   Hotstuff_test.go:261: nodes crashed: 0, latency: 174.194063ms, clearedLatency: 24.194063ms, commits: 255
   Hotstuff_test.go:261: nodes crashed: 1, latency: 175.768494ms, clearedLatency: 25.768494ms, commits: 87
   Hotstuff_test.go:261: nodes crashed: 2, latency: 175.485454ms, clearedLatency: 25.485454ms, commits: 86
*/
func Test_Hotstuff_3chain_Nodes_Gradually_Churn(t *testing.T) {
	numNodes := 7
	crashNode := []int{0, 1, 2}
	delay := 50 * time.Millisecond

	for _, num := range crashNode {
		commits, latency := runHotstuffGraduallyChurn(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay))
		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-3*delay, commits)
	}
}

/*
Hotstuff_test.go:281: nodes crashed: 0, latency: 116.870137ms, clearedLatency: 16.870137ms, commits: 254
Hotstuff_test.go:281: nodes crashed: 1, latency: 137.949586ms, clearedLatency: 37.949586ms, commits: 88
Hotstuff_test.go:281: nodes crashed: 2, latency: 118.658327ms, clearedLatency: 18.658327ms, commits: 87
*/
func Test_Hotstuff_2chain_Nodes_Gradually_Churn(t *testing.T) {
	numNodes := 7
	crashNode := []int{0, 1, 2}
	delay := 50 * time.Millisecond

	for _, num := range crashNode {
		commits, latency := runHotstuffGraduallyChurn(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay), z.WithHotstuffUseTwoChain(true))
		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-2*delay, commits)
	}
}

func runHotstuffGraduallyChurn(t *testing.T, numNodes int, numCrash int, opts ...z.Option) (int, time.Duration) {
	transp := channel.NewTransport()

	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0),
		z.WithAutostart(false))

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, opts...)
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	time.Sleep(5 * time.Second)

	if numCrash == 1 {
		nodes[len(nodes)-1].Stop()
	}

	if numCrash == 2 {
		nodes[len(nodes)-1].Stop()
		nodes[len(nodes)-2].Stop()
	}

	time.Sleep(5 * time.Second)

	nodes[len(nodes)-1].Start()
	nodes[len(nodes)-2].Start()

	time.Sleep(5 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}

	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}

// Testing 2: Byzantine failures are provoked (and recovered from) as part of end-to-end tests
func Test_Hotstuff_3chain_Nodes_Byzantine(t *testing.T) {
	numNodes := 7
	crashNode := []int{0, 1, 2}
	delay := 50 * time.Millisecond

	for _, num := range crashNode {
		commits, latency := runHotstuffByzantine(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay))
		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-3*delay, commits)
	}
}

func Test_Hotstuff_2chain_Nodes_Byzantine(t *testing.T) {
	numNodes := 7
	crashNode := []int{0, 1, 2}
	delay := 50 * time.Millisecond

	for _, num := range crashNode {
		commits, latency := runHotstuffByzantine(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay), z.WithHotstuffUseTwoChain(true))
		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-2*delay, commits)
	}
}

func runHotstuffByzantine(t *testing.T, numNodes int, faultyNodes int, opts ...z.Option) (int, time.Duration) {
	transp := channel.NewTransport()

	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0),
		z.WithAutostart(false))

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes-faultyNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, opts...)
	}

	// TODO: implement NewHotstuffByzantineTestNode
	//for i := numNodes - 1; i > numNodes-faultyNodes-1; i-- {
	//	nodes[i] = z.NewHotstuffByzantineTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, opts...)
	//}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	time.Sleep(15 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}

	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}
