package perf

import (
	"testing"
	"time"

	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/udp"
)

/*
*********************************
Performance 1: Performance under a stable leader (throughput vs latency)
*********************************
*/

func Test_Hotstuff_Nodes_Latency(t *testing.T) {
	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}

	for _, num := range numNodes {
		commits, latency := runHotstuff(t, num, z.WithHotstuffNetworkDelay(20*time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
	}
}

func Test_Hotstuff2_Nodes_Latency(t *testing.T) {
	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}

	for _, num := range numNodes {
		commits, latency := runHotstuff(t, num, z.WithHotstuffUseTwoChain(true), z.WithHotstuffNetworkDelay(20*time.Millisecond))
		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
	}
}

func Test_Hotstuff_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 100 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 2 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 4, z.WithHotstuffNetworkDelay(thr))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency-3*thr, commits)
	}
}

func Test_Hotstuff2_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 100 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 2 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 4, z.WithHotstuffNetworkDelay(thr), z.WithHotstuffUseTwoChain(true))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency-2*thr, commits)
	}
}

func runHotstuff(t *testing.T, numNodes int, opts ...z.Option) (int, time.Duration) {
	//Use this channel only when testing with adversarial network conditions
	transp := udp.NewUDP()

	// For Performance tests use this channel
	//transp := channel.NewTransport()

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

/*
*********************************
Testing 3: Performance in leader failure scenarios
*********************************
*/
func Test_Hotstuff_Throughput_Crashing_Node(t *testing.T) {
	transp := udp.NewUDP()

	numNodes := 7
	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAntiEntropy(time.Minute), z.WithHotstuffMaxMessages(0),
			z.WithAutostart(false), z.WithHotstuffViewTimeout(500*time.Millisecond))
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}
	for _, n := range nodes {
		n.Start()
	}

	startTime := time.Now()
	time.Sleep(30 * time.Second)
	nodes[len(nodes)-1].Stop()
	timeOfStop := time.Now()
	println("stopping on:", timeOfStop.String())

	time.Sleep(30 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}
	start, duration := nodes[0].GetAllLatencies()

	currentInterval := startTime
	intervalDuration := time.Second
	for i := 0; i < 60; i++ {
		thr := getThroughputPerInterval(start, duration, currentInterval, intervalDuration)
		nextInterval := currentInterval.Add(intervalDuration)
		if currentInterval.Before(timeOfStop) && timeOfStop.Before(nextInterval) {
			print("| ")
		}
		currentInterval = currentInterval.Add(intervalDuration)
		print(thr, " ")
	}

}

func getThroughputPerInterval(startMap map[hotstuff.Hash]time.Time, durationMap map[hotstuff.Hash]time.Duration, intervalStart time.Time, intervalDuration time.Duration) int {
	count := 0
	for hash, start := range startMap {
		duration, ok := durationMap[hash]
		if !ok {
			continue
		}
		end := start.Add(duration)
		if intervalStart.Before(end) && end.Before(intervalStart.Add(intervalDuration)) {
			count++
		}
	}
	return int(float64(count) / intervalDuration.Seconds())
}

func Test_Hotstuff_Throughput_Crashing_7_Node(t *testing.T) {
	transp := udp.NewUDP()

	numNodes := 7
	nodes := make([]z.TestNode, numNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf,
			z.WithAntiEntropy(20*time.Millisecond),
			z.WithHotstuffMaxMessages(0),
			z.WithAutostart(false), z.WithHotstuffViewTimeout(500*time.Millisecond))
	}

	for _, n1 := range nodes {
		for _, n2 := range nodes {
			n1.AddPeer(n2.GetAddr())
		}
	}
	for _, n := range nodes {
		n.Start()
	}

	startTime := time.Now()
	time.Sleep(30 * time.Second)
	nodes[len(nodes)-1].Stop()
	timeOfStop := time.Now()

	println("stopping on:", timeOfStop.String())

	time.Sleep(15 * time.Second)
	//nodes[len(nodes)-2].Stop()
	timeOfStop2 := time.Now()

	time.Sleep(15 * time.Second)

	for _, n := range nodes {
		n.Stop()
	}
	start, duration := nodes[0].GetAllLatencies()

	currentInterval := startTime
	intervalDuration := time.Second
	for i := 0; i < 60; i++ {
		thr := getThroughputPerInterval(start, duration, currentInterval, intervalDuration)
		nextInterval := currentInterval.Add(intervalDuration)
		if currentInterval.Before(timeOfStop) && timeOfStop.Before(nextInterval) {
			print("| ")
		}
		if currentInterval.Before(timeOfStop2) && timeOfStop2.Before(nextInterval) {
			print("| ")
		}
		currentInterval = currentInterval.Add(intervalDuration)
		print(thr, " ")
	}

}
