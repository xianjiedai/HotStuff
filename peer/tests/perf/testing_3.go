package perf

///*
//*********************************
//Testing 3: The system’s resilience to crash faults at various stages in the protocol is tested
//*********************************
//*/
//
//// TODO: HotStuff Stops when a node crashes
////stop after 5 seconds, and keep running for another 10 seconds, but the committed bocks stop increasing
////after the first node stops.
///*
//Hotstuff_test.go:117: nodes crashed: 0, latency: 175.899854ms, clearedLatency: 25.899854ms, commits: 253
//Hotstuff_test.go:117: nodes crashed: 1, latency: 327.337671ms, clearedLatency: 177.337671ms, commits: 89
//Hotstuff_test.go:117: nodes crashed: 2, latency: 163.34875ms, clearedLatency: 13.34875ms, commits: 94
//*/
//func Test_Hotstuff_Nodes_Gradually_Crash(t *testing.T) {
//	//numNodes := 7
//	//crashNode := []int{0, 1, 2}
//	numNodes := 4
//	crashNode := []int{1}
//	delay := 50 * time.Millisecond
//
//	for _, num := range crashNode {
//		commits, latency := runHotstuffGraduallyCrash(t, numNodes, num, z.WithHotstuffNetworkDelay(delay))
//		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d", num, latency, latency-3*delay, commits)
//	}
//}
//
///*
//Hotstuff_test.go:174: nodes crashed: 0, latency: 174.525529ms, clearedLatency: 24.525529ms, commits: 255
//Hotstuff_test.go:174: nodes crashed: 1, latency: 2.041500022s, clearedLatency: 1.891500022s, commits: 13
//Hotstuff_test.go:174: nodes crashed: 2, latency: 3.203945256s, clearedLatency: 3.053945256s, commits: 6
//*/
//func Test_Hotstuff_Nodes_Immediately_Crash(t *testing.T) {
//	numNodes := 7
//	crashNode := []int{0, 1, 2}
//
//	delay := 50 * time.Millisecond
//
//	for _, num := range crashNode {
//		commits, latency := runHotstuffImmediatelyCrash(t, numNodes, num, z.WithHotstuffNetworkDelay(delay))
//		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d", num, latency, latency-3*delay, commits)
//	}
//}
//
///*
//Hotstuff_test.go:150: nodes crashed: 0, latency: 111.412034ms, clearedLatency: 11.412034ms, commits: 267
//Hotstuff_test.go:150: nodes crashed: 1, latency: 108.791834ms, clearedLatency: 8.791834ms, commits: 95
//Hotstuff_test.go:150: nodes crashed: 2, latency: 117.44669ms, clearedLatency: 17.44669ms, commits: 88
//*/
//func Test_Hotstuff_2chain_Nodes_Gradually_Crash(t *testing.T) {
//	numNodes := 7
//	crashNode := []int{0, 1, 2}
//	delay := 50 * time.Millisecond
//
//	for _, num := range crashNode {
//		commits, latency := runHotstuffGraduallyCrash(t, numNodes, num,
//			z.WithHotstuffNetworkDelay(delay), z.WithHotstuffUseTwoChain(true))
//		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
//			num, latency, latency-2*delay, commits)
//	}
//}
//
///*
//Hotstuff_test.go:167: nodes crashed: 0, latency: 114.285749ms, clearedLatency: 14.285749ms, commits: 260
//Hotstuff_test.go:167: nodes crashed: 1, latency: 109.968468ms, clearedLatency: 9.968468ms, commits: 4
//Hotstuff_test.go:167: nodes crashed: 2, latency: 117.654347ms, clearedLatency: 17.654347ms, commits: 3
//*/
//func Test_Hotstuff_2chain_Nodes_Immediately_Crash(t *testing.T) {
//	numNodes := 7
//	crashNode := []int{0, 1, 2}
//
//	delay := 50 * time.Millisecond
//
//	for _, num := range crashNode {
//		commits, latency := runHotstuffImmediatelyCrash(t, numNodes, num,
//			z.WithHotstuffNetworkDelay(delay), z.WithHotstuffUseTwoChain(true))
//		t.Logf("nodes crashed: %d, latency: %s, clearedLatency: %s, commits: %d",
//			num, latency, latency-2*delay, commits)
//	}
//}
//
//func runHotstuffImmediatelyCrash(t *testing.T, numNodes int, faultyNodes int, opts ...z.Option) (int, time.Duration) {
//	transp := channel.NewTransport()
//
//	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0),
//		z.WithAutostart(false))
//
//	nodes := make([]z.TestNode, numNodes-faultyNodes)
//	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
//	for i := 0; i < numNodes-faultyNodes; i++ {
//		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, opts...)
//	}
//
//	for _, n1 := range nodes {
//		for _, n2 := range nodes {
//			n1.AddPeer(n2.GetAddr())
//		}
//	}
//
//	for _, n := range nodes {
//		n.Start()
//	}
//
//	time.Sleep(15 * time.Second)
//
//	for _, n := range nodes {
//		n.Stop()
//	}
//
//	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
//}
//
//func runHotstuffGraduallyCrash(t *testing.T, numNodes int, numCrash int, opts ...z.Option) (int, time.Duration) {
//	transp := channel.NewTransport()
//
//	opts = append(opts, z.WithAntiEntropy(time.Second), z.WithHotstuffMaxMessages(0),
//		z.WithAutostart(false), z.WithHotstuffViewTimeout(490*time.Millisecond))
//
//	nodes := make([]z.TestNode, numNodes)
//	hotstuffConf := z.NewHotstuffTemplate(t, numNodes)
//	for i := 0; i < numNodes; i++ {
//		nodes[i] = z.NewHotstuffTestNode(t, impl.NewPeer, transp, "127.0.0.1:0", i, hotstuffConf, opts...)
//	}
//
//	for _, n1 := range nodes {
//		for _, n2 := range nodes {
//			n1.AddPeer(n2.GetAddr())
//		}
//	}
//
//	for _, n := range nodes {
//		n.Start()
//	}
//
//	time.Sleep(5 * time.Second)
//
//	if numCrash > 0 {
//		numCrash--
//		t.Logf("first node stops")
//		nodes[len(nodes)-1].Stop()
//		for i := 0; i < numNodes-1; i++ {
//			nodes[i].SetRoutingEntry(nodes[len(nodes)-1].GetAddr(), "")
//		}
//	}
//
//	time.Sleep(5 * time.Second)
//
//	if numCrash > 0 {
//		numCrash--
//		t.Logf("second node stops")
//		nodes[len(nodes)-2].Stop()
//		for i := 0; i < numNodes-2; i++ {
//			nodes[i].SetRoutingEntry(nodes[len(nodes)-2].GetAddr(), "")
//		}
//	}
//
//	time.Sleep(5 * time.Second)
//
//	for _, n := range nodes {
//		n.Stop()
//	}
//
//	return len(nodes[0].GetCommittedBlocks()), nodes[0].GetMeanLatency()
//}
