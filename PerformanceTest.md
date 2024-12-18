=== RUN Test_Hotstuff_Throughput_Latency
Hotstuff_test.go:43: delay: 500ms, latency: 1.523466154s, clearedLatency: 23.466154ms commits: 26
Hotstuff_test.go:43: delay: 200ms, latency: 622.823407ms, clearedLatency: 22.823407ms commits: 69
Hotstuff_test.go:43: delay: 50ms, latency: 169.058331ms, clearedLatency: 19.058331ms commits: 263
Hotstuff_test.go:43: delay: 20ms, latency: 84.42122ms, clearedLatency: 24.42122ms commits: 530
Hotstuff_test.go:43: delay: 10ms, latency: 344.651027ms, clearedLatency: 314.651027ms commits: 21
Hotstuff_test.go:43: delay: 2ms, latency: 446.784445ms, clearedLatency: 440.784445ms commits: 10
Hotstuff_test.go:43: delay: 0s, latency: 451.391094ms, clearedLatency: 451.391094ms commits: 5
--- PASS: Test_Hotstuff_Throughput_Latency (105.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf (cached)
=== RUN Test_Hotstuff2_Throughput_Latency
Hotstuff_test.go:52: delay: 500ms, latency: 1.014442708s, clearedLatency: 14.442708ms commits: 27
Hotstuff_test.go:52: delay: 200ms, latency: 414.507827ms, clearedLatency: 14.507827ms commits: 70
Hotstuff_test.go:52: delay: 50ms, latency: 115.161814ms, clearedLatency: 15.161814ms commits: 173
Hotstuff_test.go:52: delay: 20ms, latency: 57.629915ms, clearedLatency: 17.629915ms commits: 518
Hotstuff_test.go:52: delay: 10ms, latency: 48.124315ms, clearedLatency: 28.124315ms commits: 61
Hotstuff_test.go:52: delay: 2ms, latency: 472.388949ms, clearedLatency: 468.388949ms commits: 9
Hotstuff_test.go:52: delay: 0s, latency: 25.351299ms, clearedLatency: 25.351299ms commits: 7
--- PASS: Test_Hotstuff2_Throughput_Latency (105.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf (cached)
=== RUN Test_Hotstuff_Nodes_Latency
Hotstuff_test.go:25: nodes: 2, latency: 70.198067ms, commits: 638
Hotstuff_test.go:25: nodes: 3, latency: 75.332276ms, commits: 594
Hotstuff_test.go:25: nodes: 4, latency: 94.016215ms, commits: 476
Hotstuff_test.go:25: nodes: 8, latency: 99.356837ms, commits: 450
Hotstuff_test.go:25: nodes: 12, latency: 154.838662ms, commits: 91
Hotstuff_test.go:25: nodes: 16, latency: 133.721256ms, commits: 40
Hotstuff_test.go:25: nodes: 20, latency: 557.897122ms, commits: 3
Hotstuff_test.go:25: nodes: 24, latency: 272.459488ms, commits: 1
--- PASS: Test_Hotstuff_Nodes_Latency (120.02s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf (cached)
=== RUN Test_Hotstuff2_Nodes_Latency
Hotstuff_test.go:34: nodes: 2, latency: 46.589392ms, commits: 642
Hotstuff_test.go:34: nodes: 3, latency: 50.33804ms, commits: 594
Hotstuff_test.go:34: nodes: 4, latency: 50.363714ms, commits: 593
Hotstuff_test.go:34: nodes: 8, latency: 64.728028ms, commits: 460
Hotstuff_test.go:34: nodes: 12, latency: 95.674517ms, commits: 21
Hotstuff_test.go:34: nodes: 16, latency: 102.890739ms, commits: 55
Hotstuff_test.go:34: nodes: 20, latency: 115.88754ms, commits: 3
Hotstuff_test.go:34: nodes: 24, latency: 545.054967ms, commits: 3
--- PASS: Test_Hotstuff2_Nodes_Latency (120.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf (cached)
=== RUN Test_Hotstuff_Throughput_Crashing_Node
stopping on: 2024-12-18 22:35:38.240408932 +0100 CET m=+30.001924346
6 9 9 10 9 9 9 10 9 9 9 10 9 10 9 9 10 9 9 10 9 9 9 10 9 9 10 9 9 10 | 4 2 1 1 2 2 1 1 2 2 1 1 2 2 1 1 2 2 1 1 2 2 2 0 2 2 2 0 2 2 --- PASS: Test_Hotstuff_Throughput_Crashing_Node (60.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 60.028s
=== RUN Test_Hotstuff_Nodes_Gradually_Crash
Hotstuff_test.go:230: first node stops
Hotstuff_test.go:115: nodes crashed: 1, latency: 339.849399ms, clearedLatency: 189.849399ms, commits: 100
--- PASS: Test_Hotstuff_Nodes_Gradually_Crash (15.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 15.013s
=== RUN Test_Hotstuff_2chain_Nodes_Gradually_Crash
Hotstuff_test.go:149: nodes crashed: 0, latency: 130.760927ms, clearedLatency: 30.760927ms, commits: 227
Hotstuff_test.go:230: first node stops
Hotstuff_test.go:149: nodes crashed: 1, latency: 129.078986ms, clearedLatency: 29.078986ms, commits: 81
Hotstuff_test.go:230: first node stops
Hotstuff_test.go:149: nodes crashed: 2, latency: 130.967808ms, clearedLatency: 30.967808ms, commits: 81
--- PASS: Test_Hotstuff_2chain_Nodes_Gradually_Crash (45.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.089s
=== RUN Test_Hotstuff_2chain_Nodes_Immediately_Crash
Hotstuff_test.go:168: nodes crashed: 0, latency: 122.670063ms, clearedLatency: 22.670063ms, commits: 242
Hotstuff_test.go:168: nodes crashed: 1, latency: 117.923996ms, clearedLatency: 17.923996ms, commits: 4
Hotstuff_test.go:168: nodes crashed: 2, latency: 119.718696ms, clearedLatency: 19.718696ms, commits: 3
--- PASS: Test_Hotstuff_2chain_Nodes_Immediately_Crash (45.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.066s
=== RUN Test_Hotstuff_Nodes_Immediately_Crash
Hotstuff_test.go:132: nodes crashed: 0, latency: 184.806427ms, clearedLatency: 34.806427ms, commits: 240
Hotstuff_test.go:132: nodes crashed: 1, latency: 2.049079992s, clearedLatency: 1.899079992s, commits: 13
Hotstuff_test.go:132: nodes crashed: 2, latency: 3.209028611s, clearedLatency: 3.059028611s, commits: 6
--- PASS: Test_Hotstuff_Nodes_Immediately_Crash (45.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.057s

------------------ADVERSARIALNETWORK-----------------------------------

=== RUN Test_Hotstuff_Throughput_Latency
Hotstuff_test.go:42: delay: 500ms, latency: 1.707308003s, clearedLatency: 207.308003ms commits: 23
Hotstuff_test.go:42: delay: 200ms, latency: 2.313002794s, clearedLatency: 1.713002794s commits: 16
Hotstuff_test.go:42: delay: 50ms, latency: 2.462799348s, clearedLatency: 2.312799348s commits: 8
Hotstuff_test.go:42: delay: 20ms, latency: 3.342611185s, clearedLatency: 3.282611185s commits: 9
Hotstuff_test.go:42: delay: 10ms, latency: 3.774177471s, clearedLatency: 3.744177471s commits: 6
Hotstuff_test.go:42: delay: 2ms, latency: 3.086770848s, clearedLatency: 3.080770848s commits: 7
Hotstuff_test.go:42: delay: 0s, latency: 2.92442146s, clearedLatency: 2.92442146s commits: 5
--- PASS: Test_Hotstuff_Throughput_Latency (105.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 105.034s
=== RUN Test_Hotstuff2_Throughput_Latency
Hotstuff_test.go:51: delay: 500ms, latency: 0s, clearedLatency: -1s commits: 0
Hotstuff_test.go:51: delay: 200ms, latency: 1.680319352s, clearedLatency: 1.280319352s commits: 15
Hotstuff_test.go:51: delay: 50ms, latency: 1.945738779s, clearedLatency: 1.845738779s commits: 12
Hotstuff_test.go:51: delay: 20ms, latency: 0s, clearedLatency: -40ms commits: 0
Hotstuff_test.go:51: delay: 10ms, latency: 306.219888ms, clearedLatency: 286.219888ms commits: 1
Hotstuff_test.go:51: delay: 2ms, latency: 2.174569593s, clearedLatency: 2.170569593s commits: 11
Hotstuff_test.go:51: delay: 0s, latency: 0s, clearedLatency: 0s commits: 0
--- PASS: Test_Hotstuff2_Throughput_Latency (105.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 105.025s
=== RUN Test_Hotstuff_Nodes_Latency
Hotstuff_test.go:24: nodes: 2, latency: 813.52339ms, commits: 52
Hotstuff_test.go:24: nodes: 3, latency: 2.136069635s, commits: 16
Hotstuff_test.go:24: nodes: 4, latency: 3.136406833s, commits: 8
Hotstuff_test.go:24: nodes: 8, latency: 0s, commits: 0
Hotstuff_test.go:24: nodes: 12, latency: 0s, commits: 0
Hotstuff_test.go:24: nodes: 16, latency: 0s, commits: 0
Hotstuff_test.go:24: nodes: 20, latency: 0s, commits: 0
Hotstuff_test.go:24: nodes: 24, latency: 0s, commits: 0
--- PASS: Test_Hotstuff_Nodes_Latency (120.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 120.033s
=== RUN Test_Hotstuff2_Nodes_Latency
Hotstuff_test.go:33: nodes: 2, latency: 0s, commits: 0
Hotstuff_test.go:33: nodes: 3, latency: 1.275819825s, commits: 17
Hotstuff_test.go:33: nodes: 4, latency: 0s, commits: 0
Hotstuff_test.go:33: nodes: 8, latency: 7.248767419s, commits: 3
Hotstuff_test.go:33: nodes: 12, latency: 0s, commits: 0
Hotstuff_test.go:33: nodes: 16, latency: 0s, commits: 0
Hotstuff_test.go:33: nodes: 20, latency: 0s, commits: 0
Hotstuff_test.go:33: nodes: 24, latency: 0s, commits: 0
--- PASS: Test_Hotstuff2_Nodes_Latency (120.02s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 120.044s
=== RUN Test_Hotstuff_Throughput_Crashing_Node
stopping on: 2024-12-18 22:53:19.537104899 +0100 CET m=+30.001904556
0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 | 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 --- PASS: Test_Hotstuff_Throughput_Crashing_Node (60.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 60.020s
=== RUN Test_Hotstuff_Nodes_Gradually_Crash
Hotstuff_test.go:229: first node stops
Hotstuff_test.go:114: nodes crashed: 1, latency: 0s, clearedLatency: -150ms, commits: 0
--- PASS: Test_Hotstuff_Nodes_Gradually_Crash (15.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 15.005s
=== RUN Test_Hotstuff_2chain_Nodes_Gradually_Crash
Hotstuff_test.go:148: nodes crashed: 0, latency: 0s, clearedLatency: -100ms, commits: 0
Hotstuff_test.go:229: first node stops
Hotstuff_test.go:148: nodes crashed: 1, latency: 0s, clearedLatency: -100ms, commits: 0
Hotstuff_test.go:229: first node stops
Hotstuff_test.go:148: nodes crashed: 2, latency: 0s, clearedLatency: -100ms, commits: 0
--- PASS: Test_Hotstuff_2chain_Nodes_Gradually_Crash (45.01s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.015s
=== RUN Test_Hotstuff_2chain_Nodes_Immediately_Crash
Hotstuff_test.go:167: nodes crashed: 0, latency: 0s, clearedLatency: -100ms, commits: 0
Hotstuff_test.go:167: nodes crashed: 1, latency: 4.33964819s, clearedLatency: 4.23964819s, commits: 3
Hotstuff_test.go:167: nodes crashed: 2, latency: 0s, clearedLatency: -100ms, commits: 0
--- PASS: Test_Hotstuff_2chain_Nodes_Immediately_Crash (45.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.017s
=== RUN Test_Hotstuff_Nodes_Immediately_Crash
Hotstuff_test.go:131: nodes crashed: 0, latency: 0s, clearedLatency: -150ms, commits: 0
Hotstuff_test.go:131: nodes crashed: 1, latency: 0s, clearedLatency: -150ms, commits: 0
Hotstuff_test.go:131: nodes crashed: 2, latency: 0s, clearedLatency: -150ms, commits: 0
--- PASS: Test_Hotstuff_Nodes_Immediately_Crash (45.00s)
PASS
ok go.dedis.ch/cs438/peer/tests/perf 45.014s
