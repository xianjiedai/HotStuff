package perf

import (
	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
	"testing"
	"time"
)

// Performance 2: Performance in leader failure scenarios
func Test_Hotstuff_3chain_Leader_Crash(t *testing.T) {
	numNodes := 7
	crashProb := []int{0, 5, 10, 101}
	delay := 50 * time.Millisecond

	for _, num := range crashProb {
		commits, latency := runHotstuffLeaderCrash(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay))
		t.Logf("nodes crashed Prob: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-3*delay, commits)
	}
}

func Test_Hotstuff_2chain_Leader_Crash(t *testing.T) {
	numNodes := 7
	crashProb := []int{0, 5, 10, 100}
	delay := 50 * time.Millisecond

	for _, num := range crashProb {
		commits, latency := runHotstuffLeaderCrash(t, numNodes, num,
			z.WithHotstuffNetworkDelay(delay), z.WithHotstuffUseTwoChain(true))
		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
			num, latency, latency-2*delay, commits)
	}
}

func runHotstuffLeaderCrash(t *testing.T, numNodes int, crashprob int, opts ...z.Option) (int, time.Duration) {
	transp := channel.NewTransport()

	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0),
		z.WithAutostart(false), z.WithHotstuffCrashProb(crashprob), z.WithHotstuffViewTimeout(1000*time.Millisecond))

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

	committedBlcok := 0
	meanLatency := 0 * time.Second
	for _, n1 := range nodes {
		if committedBlcok == 0 || committedBlcok < len(n1.GetCommittedBlocks()) {
			committedBlcok = len(n1.GetCommittedBlocks())
			meanLatency = n1.GetMeanLatency()
		}
	}
	return committedBlcok, meanLatency
}
