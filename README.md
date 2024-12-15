# CS438

Homework material for the "Decentralized System Engineering" course.

Provided by the DEDIS lab at EPFL.

## Run the tests

See commands in the Makefile. For example: `make` will build all tests (equivalent to `make all`).

## Quick setup

Install go = 1.23.

Run a node:

```sh
cd gui
go run gui.go start
```

Then open the web GUI page `gui/web/index.html` and enter the peer's proxy
address provided by the peer's log: `proxy server is ready to handle requests at
'127.0.0.1:xxxx'`. You can run as many peers as wanted and connect them together
using the "routing table" > "add peer" section in the WEB GUI.

## Screenshots

1. Connect to a peer's proxy

<img src="docs/assets/connect.png" width="500px">

2. Add a peer

<img src="docs/assets/add_peer.png" width="500px">

3. Exchange chat messages

<img src="docs/assets/unicast_chat.png" width="500px">

## Evaluation Graphs

To get the data for the evaluation graphs run

```shell
make test_bench_hotstuff
```

and then also run some tests with adversarial network conditions

## Run experiments under Adversarial Network conditions

We run the top command to simulate an adversarial network then run the benchmarks using the Socket transport layer and at the end of the test we remove the network conditions using the bottom command.
loss random 2

```shell
sudo tc qdisc add dev lo root netem delay 10ms limit 400000 rate 5mbit duplicate 5 reorder 5
sudo tc qdisc del dev lo root netem
```

Example output:

```
=== RUN   Test_Hotstuff_Throughput_Latency
    Hotstuff_test.go:17: delay: 500ms, latency: 1.524236071s, clearedLatency: 24.236071ms commits: 26
    Hotstuff_test.go:17: delay: 200ms, latency: 622.678628ms, clearedLatency: 22.678628ms commits: 69
    Hotstuff_test.go:17: delay: 50ms, latency: 173.632565ms, clearedLatency: 23.632565ms commits: 256
    Hotstuff_test.go:17: delay: 20ms, latency: 81.438585ms, clearedLatency: 21.438585ms commits: 549
    Hotstuff_test.go:17: delay: 10ms, latency: 44.330224ms, clearedLatency: 14.330224ms commits: 1012
    Hotstuff_test.go:17: delay: 2ms, latency: 25.968715ms, clearedLatency: 19.968715ms commits: 87
    Hotstuff_test.go:17: delay: 0s, latency: 20.194382ms, clearedLatency: 20.194382ms commits: 5
--- PASS: Test_Hotstuff_Throughput_Latency (105.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       105.143s
=== RUN   Test_Hotstuff2_Throughput_Latency
    Hotstuff_test.go:26: delay: 500ms, latency: 1.014124458s, clearedLatency: 14.124458ms commits: 27
    Hotstuff_test.go:26: delay: 200ms, latency: 415.014625ms, clearedLatency: 15.014625ms commits: 70
    Hotstuff_test.go:26: delay: 50ms, latency: 115.633655ms, clearedLatency: 15.633655ms commits: 257
    Hotstuff_test.go:26: delay: 20ms, latency: 54.43514ms, clearedLatency: 14.43514ms commits: 549
    Hotstuff_test.go:26: delay: 10ms, latency: 29.447851ms, clearedLatency: 9.447851ms commits: 1016
    Hotstuff_test.go:26: delay: 2ms, latency: 9.427399ms, clearedLatency: 5.427399ms commits: 194
    Hotstuff_test.go:26: delay: 0s, latency: 13.27555ms, clearedLatency: 13.27555ms commits: 6
--- PASS: Test_Hotstuff2_Throughput_Latency (105.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       105.146s
=== RUN   Test_Hotstuff_Nodes_Latency
    Hotstuff_test.go:35: nodes: 2, latency: 69.832079ms, commits: 641
    Hotstuff_test.go:35: nodes: 3, latency: 75.30297ms, commits: 594
    Hotstuff_test.go:35: nodes: 4, latency: 75.494368ms, commits: 593
    Hotstuff_test.go:35: nodes: 8, latency: 99.596492ms, commits: 449
    Hotstuff_test.go:35: nodes: 12, latency: 281.272953ms, commits: 78
    Hotstuff_test.go:35: nodes: 16, latency: 122.322465ms, commits: 19
    Hotstuff_test.go:35: nodes: 20, latency: 1.290372593s, commits: 5
    Hotstuff_test.go:35: nodes: 24, latency: 275.815542ms, commits: 2
--- PASS: Test_Hotstuff_Nodes_Latency (120.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       120.264s
=== RUN   Test_Hotstuff2_Nodes_Latency
    Hotstuff_test.go:44: nodes: 2, latency: 46.625326ms, commits: 641
    Hotstuff_test.go:44: nodes: 3, latency: 50.313773ms, commits: 594
    Hotstuff_test.go:44: nodes: 4, latency: 50.740441ms, commits: 589
    Hotstuff_test.go:44: nodes: 8, latency: 65.916845ms, commits: 453
    Hotstuff_test.go:44: nodes: 12, latency: 85.229347ms, commits: 111
    Hotstuff_test.go:44: nodes: 16, latency: 84.069572ms, commits: 22
    Hotstuff_test.go:44: nodes: 20, latency: 164.432098ms, commits: 4
    Hotstuff_test.go:44: nodes: 24, latency: 217.553477ms, commits: 3
--- PASS: Test_Hotstuff2_Nodes_Latency (120.02s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       120.263s
=== RUN   Test_Hotstuff_Faulty_Nodes_Latency
    Hotstuff_test.go:54: nodes: 4, latency: 2.227348485s, commits: 12
    Hotstuff_test.go:54: nodes: 8, latency: 1.261735574s, commits: 23
    Hotstuff_test.go:54: nodes: 12, latency: 1.092009568s, commits: 29
    Hotstuff_test.go:54: nodes: 16, latency: 1.363198759s, commits: 23
    Hotstuff_test.go:54: nodes: 20, latency: 966.520179ms, commits: 24
--- PASS: Test_Hotstuff_Faulty_Nodes_Latency (75.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       75.163s
```

And for adversarial networks:

```
=== RUN   Test_Hotstuff_Throughput_Latency
    Hotstuff_test.go:18: delay: 500ms, latency: 1.948797195s, clearedLatency: 448.797195ms commits: 20
    Hotstuff_test.go:18: delay: 200ms, latency: 3.44214061s, clearedLatency: 2.84214061s commits: 7
    Hotstuff_test.go:18: delay: 50ms, latency: 5.116036635s, clearedLatency: 4.966036635s commits: 4
    Hotstuff_test.go:18: delay: 20ms, latency: 6.193303968s, clearedLatency: 6.133303968s commits: 2
    Hotstuff_test.go:18: delay: 10ms, latency: 0s, clearedLatency: -30ms commits: 0
    Hotstuff_test.go:18: delay: 2ms, latency: 0s, clearedLatency: -6ms commits: 0
    Hotstuff_test.go:18: delay: 0s, latency: 0s, clearedLatency: 0s commits: 0
--- PASS: Test_Hotstuff_Throughput_Latency (105.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf
=== RUN   Test_Hotstuff2_Throughput_Latency
    Hotstuff_test.go:27: delay: 500ms, latency: 0s, clearedLatency: -1s commits: 0
    Hotstuff_test.go:27: delay: 200ms, latency: 2.791129719s, clearedLatency: 2.391129719s commits: 9
    Hotstuff_test.go:27: delay: 50ms, latency: 0s, clearedLatency: -100ms commits: 0
    Hotstuff_test.go:27: delay: 20ms, latency: 3.29752307s, clearedLatency: 3.25752307s commits: 6
    Hotstuff_test.go:27: delay: 10ms, latency: 0s, clearedLatency: -20ms commits: 0
    Hotstuff_test.go:27: delay: 2ms, latency: 4.174010303s, clearedLatency: 4.170010303s commits: 5
    Hotstuff_test.go:27: delay: 0s, latency: 0s, clearedLatency: 0s commits: 0
--- PASS: Test_Hotstuff2_Throughput_Latency (105.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf
=== RUN   Test_Hotstuff_Nodes_Latency
    Hotstuff_test.go:36: nodes: 2, latency: 509.992961ms, commits: 62
    Hotstuff_test.go:36: nodes: 3, latency: 1.966061173s, commits: 16
    Hotstuff_test.go:36: nodes: 4, latency: 2.862978359s, commits: 10
    Hotstuff_test.go:36: nodes: 8, latency: 0s, commits: 0
    Hotstuff_test.go:36: nodes: 12, latency: 0s, commits: 0
    Hotstuff_test.go:36: nodes: 16, latency: 0s, commits: 0
    Hotstuff_test.go:36: nodes: 20, latency: 0s, commits: 0
    Hotstuff_test.go:36: nodes: 24, latency: 0s, commits: 0
--- PASS: Test_Hotstuff_Nodes_Latency (120.02s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       120.045s
=== RUN   Test_Hotstuff2_Nodes_Latency
    Hotstuff_test.go:45: nodes: 2, latency: 0s, commits: 0
    Hotstuff_test.go:45: nodes: 3, latency: 0s, commits: 0
    Hotstuff_test.go:45: nodes: 4, latency: 2.125715958s, commits: 12
    Hotstuff_test.go:45: nodes: 8, latency: 0s, commits: 0
    Hotstuff_test.go:45: nodes: 12, latency: 14.487187644s, commits: 1
    Hotstuff_test.go:45: nodes: 16, latency: 0s, commits: 0
    Hotstuff_test.go:45: nodes: 20, latency: 0s, commits: 0
    Hotstuff_test.go:45: nodes: 24, latency: 0s, commits: 0
--- PASS: Test_Hotstuff2_Nodes_Latency (120.02s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       120.048s
=== RUN   Test_Hotstuff_Faulty_Nodes_Latency
    Hotstuff_test.go:55: nodes: 4, latency: 2.230486307s, commits: 12
    Hotstuff_test.go:55: nodes: 8, latency: 1.266327645s, commits: 23
    Hotstuff_test.go:55: nodes: 12, latency: 1.09321985s, commits: 29
    Hotstuff_test.go:55: nodes: 16, latency: 1.374133506s, commits: 23
    Hotstuff_test.go:55: nodes: 20, latency: 982.891716ms, commits: 24
--- PASS: Test_Hotstuff_Faulty_Nodes_Latency (75.01s)
PASS
ok      go.dedis.ch/cs438/peer/tests/perf       75.164s
```

Interpretation Bulletpoints:

1. Faster commits under "normal" network
2. Faster commits for 2 chained hotstuff (under normal conditions)
    - Fewer blocks to commit -> lower latency
    - Number of commits roughly equal -> equal throughput
3. Worse performance under adversarial network for 2 chain hotstuff
    - Commit rule of 2 chain network checks that view of parent is exactly one less but when a timeout happened (e.g. message loss) -> block cannot be committed
4. For normal network: Optimal Network Delay is around 10ms. If it is faster the network is overwhealmed and performs worse (that is expected behaviour)
5. The more nodes in the system the higher is the latency and lower throughput for commits
    - More nodes -> more messages needed for consensus
6. Test with Faulty nodes have more commits the more nodes are in the network
    - Because of the design of the test and the Round Robin leader mode: Currently all faulty nodes are coming after another in the leader queue. If I am a proposer and the next leader after me crashed it is impossible to reach consensus since all the vote messages will be sent to this node. So for 4 Nodes with nr 4 faulty we always have two rounds that go normal until nr 3 proposes. Then there is a timeout for this view and also for the view where nr 4 is proposer. Thus two rounds waiting for the timeout and then two valid rounds again.
      If we have 16 nodes total we test with 5 crashed nodes in the end. Thus we have 10 normal rounds followed by 6 rounds of timeout. Therefore it can happen that those experiments perform better dispite the increased complexity when adding nodes to the system.
7. It looks like adversarial networks have the least impact on the test with faulty leaders
    - Probably because they have to wait for timeouts anyway and therefore one timeout more or less does not change the latency dramatically.
