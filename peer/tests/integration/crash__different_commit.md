GOROOT=/usr/local/go #gosetup
GOPATH=/Users/xdai/go #gosetup
/usr/local/go/bin/go test -c -o /Users/xdai/Library/Caches/JetBrains/GoLand2023.2/tmp/GoLand/___Test_Hotstuff_Integration_Consensus_CrashFault_in_go_dedis_ch_cs438_peer_tests_integration.test go.dedis.ch/cs438/peer/tests/integration #gosetup
/usr/local/go/bin/go tool test2json -t /Users/xdai/Library/Caches/JetBrains/GoLand2023.2/tmp/GoLand/___Test_Hotstuff_Integration_Consensus_CrashFault_in_go_dedis_ch_cs438_peer_tests_integration.test -test.v -test.paniconexit0 -test.run ^\QTest_Hotstuff_Integration_Consensus_CrashFault\E$
=== RUN   Test_Hotstuff_Integration_Consensus_CrashFault
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:146 > 127.0.0.1:1    : starting node
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:146 > 127.0.0.1:2    : starting node
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:146 > 127.0.0.1:3    : starting node
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:146 > 127.0.0.1:4    : starting node
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:906 > 127.0.0.1:1    : sending heartbeats is deactivated
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:906 > 127.0.0.1:3    : sending heartbeats is deactivated
2024-12-17T00:32:33+01:00 WRN ../../impl/impl.go:897 > error sending local status: no neighbour found
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:906 > 127.0.0.1:4    : sending heartbeats is deactivated
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 0
2024-12-17T00:32:33+01:00 INF ../../impl/impl.go:906 > 127.0.0.1:2    : sending heartbeats is deactivated
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:537 > OnPropose: liveness condition failed
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:537 > OnPropose: liveness condition failed
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:537 > OnPropose: liveness condition failed
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(1) view:1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(1) for view: 1: PwWx5lLd
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(0) view:1
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:537 > OnPropose: liveness condition failed
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(0) for view: 1: PwWx5lLd
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(2) view:1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(2) for view: 1: PwWx5lLd
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 1 in hsVerifyCert has created a QC: QC{ hash: PwWx5l, IDs: [ 1 0 2 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(3) view:1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(3) for view: 1: PwWx5lLd
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(0) view:2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(0) for view: 2: B049bcPB
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(2) view:2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(2) for view: 2: B049bcPB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(1) view:2
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(1) for view: 2: B049bcPB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 2 in hsVerifyCert has created a QC: QC{ hash: B049bc, IDs: [ 0 2 1 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(3) view:2
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(3) for view: 2: B049bcPB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(3) view:3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(3) for view: 3: DW9Qjx/c
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(2) view:3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(2) for view: 3: DW9Qjx/c
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(0) view:3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(0) for view: 3: DW9Qjx/c
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 3 in hsVerifyCert has created a QC: QC{ hash: DW9Qjx, IDs: [ 3 2 0 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(1) view:3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(1) for view: 3: DW9Qjx/c
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(0) view:4
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(0) for view: 4: yeIp97VO
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(3) view:4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(3) for view: 4: yeIp97VO
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(2) view:4
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(2) for view: 4: yeIp97VO
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 0 in hsVerifyCert has created a QC: QC{ hash: yeIp97, IDs: [ 2 0 3 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 0
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(1) view:4
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(1) for view: 4: yeIp97VO
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 5
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 5
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 5
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 5
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(0) view:5
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(0) for view: 5: 8d4hKFj4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(1) view:5
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(1) for view: 5: 8d4hKFj4
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(3) view:5
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(3) for view: 5: 8d4hKFj4
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 1 in hsVerifyCert has created a QC: QC{ hash: 8d4hKF, IDs: [ 0 1 3 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 1
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 6
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 6
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(2) view:5
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(2) for view: 5: 8d4hKFj4
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 6
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 6
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(2) view:6
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(2) for view: 6: vvoJXONB
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(1) view:6
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(1) for view: 6: vvoJXONB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(3) view:6
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(3) for view: 6: vvoJXONB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 2 in hsVerifyCert has created a QC: QC{ hash: vvoJXO, IDs: [ 3 2 1 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 2
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 7
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 7
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(0) view:6
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(0) for view: 6: vvoJXONB
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(3) view:7
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(3) for view: 7: zjai1OFi
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(2) view:7
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(2) for view: 7: zjai1OFi
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 7
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 7
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:4 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(1) view:7
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(1) for view: 7: zjai1OFi
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 3 in hsVerifyCert has created a QC: QC{ hash: zjai1O, IDs: [ 3 2 1 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 3
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 3: 8
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 3 got new Vote(0) view:7
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 3 OnVote(0) for view: 7: zjai1OFi
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 3 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 8
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 8
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(0) view:8
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(0) for view: 8: O8vhf8iY
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 8
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:4 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(3) view:8
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(3) for view: 8: O8vhf8iY
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 3 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(2) view:8
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(2) for view: 8: O8vhf8iY
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 0 in hsVerifyCert has created a QC: QC{ hash: O8vhf8, IDs: [ 0 3 2 ] }
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 0
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 9
2024-12-17T00:32:33+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:33+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
Hotstuff_test.go:403: First node crashed
2024-12-17T00:32:34+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:34+01:00 WRN ../../impl/impl.go:869 > 0: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:34+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:34+01:00 WRN ../../impl/impl.go:869 > 2: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:34+01:00 INF ../../impl/impl.go:886 > 127.0.0.1:4    : stopping node
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[3:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 0 got new Vote(1) view:8
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 0 OnVote(1) for view: 8: O8vhf8iY
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 9
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 9
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(0) view:9
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(1) view:9
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(0) for view: 9: JfuCGLNb
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(1) for view: 9: JfuCGLNb
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 1 got new Vote(2) view:9
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 1 OnVote(2) for view: 9: JfuCGLNb
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 1 in hsVerifyCert has created a QC: QC{ hash: JfuCGL, IDs: [ 2 0 1 ] }
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 1
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 10
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[0:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 10
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(2) view:10
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(2) for view: 10: Fe3c9tVq
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(1) view:10
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(1) for view: 10: Fe3c9tVq
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 0: 10
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 0 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:SerdeNewViewMsg from:127.0.0.1:3 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:36 > VoteCallback: 2 got new Vote(0) view:10
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:350 > 2 OnVote(0) for view: 10: Fe3c9tVq
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:418 > HT ID: 2 in hsVerifyCert has created a QC: QC{ hash: Fe3c9t, IDs: [ 2 1 0 ] }
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 0 received msg:vote from:127.0.0.1:3 for: map[2:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:139 > Propose() is called by: 2
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 2: 11
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 2 received msg:vote from:127.0.0.1:3 for: map[3:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 2 sent everything
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:1 for: map[1:{}]
2024-12-17T00:32:34+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:1 for: map[2:{}]
2024-12-17T00:32:35+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:35+01:00 WRN ../../impl/impl.go:869 > 0: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:35+01:00 WRN ../../impl/impl.go:869 > 1: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:36+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 3 is calling OnLocalTimeout: in view 8
2024-12-17T00:32:36+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 3 is in OnRemoteTimeout: {3 8 [ 3 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: zjai1O, IDs: [ 1 2 3 ] } }}
2024-12-17T00:32:36+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:36+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:36+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:36+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:36+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:36+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 1 is calling OnLocalTimeout: in view 10
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 1 is in OnRemoteTimeout: {1 10 [ 1 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: JfuCGL, IDs: [ 1 2 0 ] } }}
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 0 is calling OnLocalTimeout: in view 10
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 0 is in OnRemoteTimeout: {0 10 [ 0 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: JfuCGL, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 2 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 2 is in OnRemoteTimeout: {2 11 [ 2 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:37+01:00 WRN ../../impl/impl.go:869 > 1: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:37+01:00 WRN ../../impl/impl.go:869 > 0: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:37+01:00 WRN ../../impl/callbacks.go:233 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:37+01:00 DBG ../../impl/hotstuff.go:201 > OnPropose is called in node 1: 11
2024-12-17T00:32:37+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:SerdeNewViewMsg from:127.0.0.1:2 for: map[2:{}]
2024-12-17T00:32:37+01:00 DBG ../../impl/callbacks.go:120 > 1 received msg:vote from:127.0.0.1:2 for: map[3:{}]
2024-12-17T00:32:37+01:00 DBG ../../impl/hotstuff.go:306 > OnPropose: 1 sent everything
2024-12-17T00:32:38+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:38+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:38+01:00 WRN ../../impl/impl.go:869 > 0: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:39+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 3 is calling OnLocalTimeout: in view 8
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:39+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 3 is in OnRemoteTimeout: {3 8 [ 3 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: zjai1O, IDs: [ 2 3 1 ] } }}
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:39+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:39+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:39+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 0 is calling OnLocalTimeout: in view 10
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 0 is in OnRemoteTimeout: {0 10 [ 0 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: JfuCGL, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 2 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 2 is in OnRemoteTimeout: {2 11 [ 2 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 1 2 0 ] } }}
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 1 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:40+01:00 WRN ../../impl/impl.go:869 > 0: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:40+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:40+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 1 is in OnRemoteTimeout: {1 11 [ 1 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:41+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:41+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
Hotstuff_test.go:409: Second node crashed
2024-12-17T00:32:42+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 3 is calling OnLocalTimeout: in view 8
2024-12-17T00:32:42+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 3 is in OnRemoteTimeout: {3 8 [ 3 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: zjai1O, IDs: [ 3 1 2 ] } }}
2024-12-17T00:32:42+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:42+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:42+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:42+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:42+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:42+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:42+01:00 INF ../../impl/impl.go:886 > 127.0.0.1:3    : stopping node
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 2 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 0 is calling OnLocalTimeout: in view 10
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 2 is in OnRemoteTimeout: {2 11 [ 2 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 0 is in OnRemoteTimeout: {0 10 [ 0 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: JfuCGL, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 1 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:43+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 1 is in OnRemoteTimeout: {1 11 [ 1 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 1 2 0 ] } }}
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:43+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:44+01:00 WRN ../../impl/impl.go:869 > 1: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:44+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:45+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 3 is calling OnLocalTimeout: in view 8
2024-12-17T00:32:45+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 3 is in OnRemoteTimeout: {3 8 [ 3 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: zjai1O, IDs: [ 1 2 3 ] } }}
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:45+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 0 is calling OnLocalTimeout: in view 10
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 2 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 2 is in OnRemoteTimeout: {2 11 [ 2 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 0 is in OnRemoteTimeout: {0 10 [ 0 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: JfuCGL, IDs: [ 1 2 0 ] } }}
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:204 > HT ID 1 is calling OnLocalTimeout: in view 11
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:46+01:00 DBG ../../impl/synchronizer.go:262 > HT ID 1 is in OnRemoteTimeout: {1 11 [ 1 ] <nil> { TC{ view: 0, IDs: [ ] } QC{ hash: Fe3c9t, IDs: [ 0 1 2 ] } }}
2024-12-17T00:32:46+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:46+01:00 WRN ../../impl/impl.go:897 > error sending local status: error sending status to neighbour: error sending broadcast packet: timeout reached after 1000000000
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:46+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:47+01:00 WRN ../../impl/impl.go:869 > 1: error processing message: failed to call handler: error sending ack: error sending ack: timeout reached after 1000000000
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:630 > error sending packet: timeout reached after 1000000000
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:4    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:3
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:3    : forward to random neigh 127.0.0.1:4
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:2    : forward to random neigh 127.0.0.1:1
2024-12-17T00:32:47+01:00 WRN ../../impl/callbacks.go:655 > 127.0.0.1:1    : forward to random neigh 127.0.0.1:2
node: 0  has commited blocks of length: 7
node: 1  has commited blocks of length: 8
--- PASS: Test_Hotstuff_Integration_Consensus_CrashFault (15.00s)
PASS