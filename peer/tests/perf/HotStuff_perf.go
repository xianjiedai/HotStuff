package perf

/*
Hotstuff_test.go:37: nodes: 2, latency: 80.264162ms, clearedLatency: 8.264162ms, commits: 557
Hotstuff_test.go:37: nodes: 3, latency: 121.467358ms, clearedLatency: 13.467358ms, commits: 367
Hotstuff_test.go:37: nodes: 4, latency: 156.612639ms, clearedLatency: 12.612639ms, commits: 284
Hotstuff_test.go:37: nodes: 7, latency: 278.574559ms, clearedLatency: 26.574559ms, commits: 158
Hotstuff_test.go:37: nodes: 10, latency: 400.73759ms, clearedLatency: 40.73759ms, commits: 109
Hotstuff_test.go:37: nodes: 13, latency: 526.456232ms, clearedLatency: 58.456232ms, commits: 82
Hotstuff_test.go:37: nodes: 16, latency: 651.033551ms, clearedLatency: 75.033551ms, commits: 66
Hotstuff_test.go:37: nodes: 19, latency: 783.699855ms, clearedLatency: 99.699855ms, commits: 54
*/
//func Test_Hotstuff_Nodes_Latency(t *testing.T) {
//	//numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}
//	numNodes := []int{2, 3, 4, 7, 10, 13, 16, 19}
//
//	for _, num := range numNodes {
//		delay := time.Duration(num*12) * time.Millisecond
//		commits, latency := runHotstuff(t, num, z.WithHotstuffNetworkDelay(delay))
//		t.Logf("nodes: %d, latency: %s, clearedLatency: %s, commits: %d", num, latency, latency-3*delay, commits)
//	}
//}

//func Test_Hotstuff2_Nodes_Latency(t *testing.T) {
//	//numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}
//	numNodes := []int{2, 3, 4, 7, 10, 13, 16, 19}
//
//	for _, num := range numNodes {
//		commits, latency := runHotstuff(t, num, z.WithHotstuffUseTwoChain(true), z.WithHotstuffNetworkDelay(20*time.Millisecond))
//		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
//	}
//}

//// This is only used to run tests for debugging
//func Test_Hotstuff_TEST(t *testing.T) {
//	numNodes := []int{2, 3, 4, 8, 12, 16, 20, 24}
//	for _, num := range numNodes {
//		commits, latency := runHotstuff(t, num, z.WithHotstuffNetworkDelay(100*time.Millisecond))
//		t.Logf("nodes: %d, latency: %s, commits: %d", num, latency, commits)
//		return
//	}
//}
