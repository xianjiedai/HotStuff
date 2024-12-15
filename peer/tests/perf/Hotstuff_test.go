package perf

import (
	"testing"
	"time"

	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
	"go.dedis.ch/cs438/transport/udp"
)

func Test_Hotstuff_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 2 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 5, z.WithHotstuffNetworkDelay(thr))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency - 3 * thr, commits)
	}
}

func Test_Hotstuff2_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 2 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 5, z.WithHotstuffNetworkDelay(thr), z.WithHotstuffUseTwoChain(true))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency - 2 * thr, commits)
	}
}

func Test_Hotstuff_Nodes_Latency(t *testing.T) {
	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}

	for _, num := range numNodes {
		commits, latency := runHotstuff(t, num, z.WithHotstuffNetworkDelay(20 * time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
	}
}

func Test_Hotstuff2_Nodes_Latency(t *testing.T) {
	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}

	for _, num := range numNodes {
		commits, latency := runHotstuff(t, num, z.WithHotstuffUseTwoChain(true), z.WithHotstuffNetworkDelay(20 * time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
	}
}


func Test_Hotstuff_Faulty_Nodes_Latency(t *testing.T) {
	numNodes := []int{4, 8, 12, 16, 20}

	for _, num := range numNodes {
		commits, latency := runFaultyHotstuff(t, num, z.WithHotstuffNetworkDelay(50 * time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
	}
}



// This is only used to run tests for debugging
func Test_Hotstuff_TEST(t *testing.T) {
	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}
	for _, num := range numNodes {
		commits, latency := runHotstuff(t, num, z.WithHotstuffNetworkDelay(100 * time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
		return
	}
}



func runHotstuff(t *testing.T, numNodes int, opts ...z.Option) (int, time.Duration) {
	// Use this channel only when testing with adversarial network conditions
	transp := udp.NewUDP()

	// For Performance tests use this channel
	// transp := channel.NewTransport()


	opts = append(opts, z.WithAntiEntropy(time.Minute), z.WithHotstuffMaxMessages(0), z.WithAutostart(false))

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

	time.Sleep(15 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}

	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}



func runFaultyHotstuff(t *testing.T, numNodes int, opts ...z.Option) (int, time.Duration) {
	transp := channel.NewTransport()

	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0), z.WithHotstuffViewTimeout(time.Second), z.WithAutostart(false))

	faultyNodes := (numNodes - 1) / 3
	nodes := make([]z.TestNode, numNodes- faultyNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes - faultyNodes; i++ {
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

	time.Sleep(15 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}

	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
}