package perf

import (
	"testing"
	"time"

	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/peer/impl"
	"go.dedis.ch/cs438/transport/channel"
)

/*
*********************************
Performance 1: Performance under a stable leader (throughput vs latency)
*********************************
*/
/*
   Hotstuff_test.go:27: delay: 500ms, latency: 1.519668072s, clearedLatency: 19.668072ms commits: 26
   Hotstuff_test.go:27: delay: 200ms, latency: 617.990667ms, clearedLatency: 17.990667ms commits: 69
   Hotstuff_test.go:27: delay: 100ms, latency: 316.094331ms, clearedLatency: 16.094331ms commits: 139
   Hotstuff_test.go:27: delay: 50ms, latency: 166.74739ms, clearedLatency: 16.74739ms commits: 267
   Hotstuff_test.go:27: delay: 20ms, latency: 73.671131ms, clearedLatency: 13.671131ms commits: 608
   Hotstuff_test.go:27: delay: 10ms, latency: 38.48867ms, clearedLatency: 8.48867ms commits: 900
   Hotstuff_test.go:27: delay: 0s, latency: 15.839201ms, clearedLatency: 15.839201ms commits: 6
*/
func Test_Hotstuff_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 100 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 4, z.WithHotstuffNetworkDelay(thr))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency-3*thr, commits)
	}
}

/*
Run 1:

	Hotstuff_test.go:36: delay: 500ms, latency: 1.011113459s, clearedLatency: 11.113459ms commits: 27
	Hotstuff_test.go:36: delay: 200ms, latency: 412.42587ms, clearedLatency: 12.42587ms commits: 70
	Hotstuff_test.go:36: delay: 100ms, latency: 210.920244ms, clearedLatency: 10.920244ms commits: 140
	*****Hotstuff_test.go:36: delay: 50ms, latency: 110.199801ms, clearedLatency: 10.199801ms commits: 61
	Hotstuff_test.go:36: delay: 20ms, latency: 51.158204ms, clearedLatency: 11.158204ms commits: 577
	Hotstuff_test.go:36: delay: 10ms, latency: 29.39348ms, clearedLatency: 9.39348ms commits: 1018
	Hotstuff_test.go:36: delay: 0s, latency: 11.378041ms, clearedLatency: 11.378041ms commits: 7

Run 2:

	Hotstuff_test.go:46: delay: 500ms, latency: 1.012119955s, clearedLatency: 12.119955ms commits: 27
	Hotstuff_test.go:46: delay: 200ms, latency: 412.002115ms, clearedLatency: 12.002115ms commits: 70
	Hotstuff_test.go:46: delay: 100ms, latency: 212.040926ms, clearedLatency: 12.040926ms commits: 139
	*****Hotstuff_test.go:46: delay: 50ms, latency: 111.269223ms, clearedLatency: 11.269223ms commits: 37
	Hotstuff_test.go:46: delay: 20ms, latency: 49.287888ms, clearedLatency: 9.287888ms commits: 606
	Hotstuff_test.go:46: delay: 10ms, latency: 25.724096ms, clearedLatency: 5.724096ms commits: 953
	Hotstuff_test.go:46: delay: 0s, latency: 9.955619ms, clearedLatency: 9.955619ms commits: 7

Run 3:

	Hotstuff_test.go:58: delay: 500ms, latency: 1.011929163s, clearedLatency: 11.929163ms commits: 27
	Hotstuff_test.go:58: delay: 200ms, latency: 412.35408ms, clearedLatency: 12.35408ms commits: 70
	Hotstuff_test.go:58: delay: 100ms, latency: 212.150651ms, clearedLatency: 12.150651ms commits: 139
	*****Hotstuff_test.go:58: delay: 50ms, latency: 141.818081ms, clearedLatency: 41.818081ms commits: 193
	Hotstuff_test.go:58: delay: 20ms, latency: 49.189413ms, clearedLatency: 9.189413ms commits: 608
	Hotstuff_test.go:58: delay: 10ms, latency: 25.550832ms, clearedLatency: 5.550832ms commits: 1172
	Hotstuff_test.go:58: delay: 0s, latency: 10.095268ms, clearedLatency: 10.095268ms commits: 7
*/
func Test_Hotstuff2_Throughput_Latency(t *testing.T) {
	throughput := []time.Duration{500 * time.Millisecond, 200 * time.Millisecond, 100 * time.Millisecond, 50 * time.Millisecond, 20 * time.Millisecond, 10 * time.Millisecond, 0}

	for _, thr := range throughput {
		commits, latency := runHotstuff(t, 4, z.WithHotstuffNetworkDelay(thr), z.WithHotstuffUseTwoChain(true))
		t.Logf("delay: %s, latency: %s, clearedLatency: %s commits: %d", thr, latency, latency-2*thr, commits)
	}
}

func runHotstuff(t *testing.T, numNodes int, opts ...z.Option) (int, time.Duration) {
	//Use this channel only when testing with adversarial network conditions
	//transp := udp.NewUDP()

	// For Performance tests use this channel
	transp := channel.NewTransport()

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
