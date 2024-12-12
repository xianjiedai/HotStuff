package perf

import (
	"testing"
	"time"

	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
)




func Test_Hotstuff_Consensus_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{time.Second, 500 * time.Millisecond, 200 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond}

	for _, thr := range throughput {
		latency := runHotstuff(t, 5, thr)
		println(thr, latency)
	}
}


func Test_Hotstuff_Consensus_Nodes_Latency(t *testing.T) {
	numNodes := []int{2,4,8,16}

	for _, num := range numNodes {
		latency := runHotstuff(t, num, 100 * time.Millisecond)
		println(num, latency)
	}
}


func runHotstuff(t *testing.T, numNodes int, throughput time.Duration) time.Duration {
	transp := channel.NewTransport()

	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0), z.WithHotstuffNetworkDelay(throughput), z.WithHotstuffViewTimeout(time.Hour), z.WithAutostart(false))
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}

	for _, n := range nodes {
		n.Start()
	}

	time.Sleep(10 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}

	return nodes[0].GetMeanLatency()
}