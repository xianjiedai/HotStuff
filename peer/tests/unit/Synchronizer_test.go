package unit

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/transport/channel"
)

/*
1. local timer timeout will call OnLocalTimeout:
	1.1 types.HSTimeoutMsg is broadcast (GetOuts())
	1.2 s.timeouts[timeout.View] is updated by 1 & only 1 types.HSTimeoutMsg
	1.3 s.View() is the unchanged

2. upon receiving one/quorum hs.TimeoutMsg from others:
	<one ~ quorum-1>
		2.1 OnRemoteTimeout is called
		2.2 s.timeouts[timeout.View] is updated by 1 & only 1 types.HSTimeoutMsg each time
		2.3 s.View() is unchanged
	<quorum ~ n>
		2.4 s.timeouts[timeout.View] is updated with at least a quorum of types.HSTimeoutMsg
		2.5 s.View() is increased
		2.6 highTC is updated
		2.7 check INs & OUTs (new newView is sent)

3. upon receiving newView Msg:
	3.1 check TC & QC update
	3.2 check viewNum update
	if I am the leader:
		3.3 call consensus.Propose()
	if not:
		3.4 send new leader a HSNewViewMsg wrapped in PrivateMessage

4. Advance view with TC/QC, caused by:
	a. receiving a quorum of votes (QC)
	b. reiceiving a quorum of timeout msg (TC)
	c. committing more than one block / receiving a poposal with #view > s.View()+1 (in catch-up mode)
		when receiving a proposal, advance view to the latest
*/

// TODO XJ: marshal interface error (failed)
// Test_HT_RemoteTimeout_LessQuorum (Test 2.1): test when remote timeout (less than quorum)
func Test_HT_RemoteTimeout_LessQuorum(t *testing.T) {
	transp := channel.NewTransport()
	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
		defer nodes[i].Stop()
	}
	node0 := nodes[0]
	node1 := nodes[1]
	node0.AddPeer(node1.GetAddr())
	node1.AddPeer(node0.GetAddr())

	currView := node1.Peer.GetSyncView()
	require.Equal(t, hs.View(0), node1.Peer.GetHTStopVote())

	//start timer and wait long enough (> view duration)
	node0.Peer.StartSyncTimer()
	node1.Peer.StartSyncTimer()
	time.Sleep(time.Second * 9)

	// after timeout:
	//1. ht.stopvote is increased
	require.Equal(t, currView, node1.Peer.GetHTStopVote())
	require.Equal(t, currView, node0.Peer.GetHTStopVote())

	//2. broadcast hs.TimeoutMsg
	n1Outs := node1.GetOuts()
	require.Equal(t, 1, len(n1Outs))
	n0Outs := node0.GetOuts()
	require.Equal(t, 1, len(n0Outs))
	//3. sync timeout map is updated with one
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
}

// TODO XJ: marshal interface error (failed)
// Test_HT_RemoteTimeout_Quorum (Test 2.2): test when remote timeout (larger or equal to quorum)
func Test_HT_RemoteTimeout_Quorum(t *testing.T) {
	transp := channel.NewTransport()
	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
		defer nodes[i].Stop()
	}
	node0 := nodes[0]
	node1 := nodes[1]
	node2 := nodes[2]
	node3 := nodes[3]
	node0.AddPeer(node1.GetAddr())
	node0.AddPeer(node2.GetAddr())
	node0.AddPeer(node3.GetAddr())
	node1.AddPeer(node0.GetAddr())
	node1.AddPeer(node2.GetAddr())
	node1.AddPeer(node3.GetAddr())
	node2.AddPeer(node0.GetAddr())
	node2.AddPeer(node1.GetAddr())
	node2.AddPeer(node3.GetAddr())
	node3.AddPeer(node0.GetAddr())
	node3.AddPeer(node1.GetAddr())
	node3.AddPeer(node2.GetAddr())

	currView := node1.Peer.GetSyncView()
	require.Equal(t, hs.View(0), node1.Peer.GetHTStopVote())

	//start timer and wait long enough (> view duration)
	node0.Peer.StartSyncTimer()
	node1.Peer.StartSyncTimer()
	node2.Peer.StartSyncTimer()
	node3.Peer.StartSyncTimer()
	time.Sleep(time.Second * 8)

	// after timeout:
	//1. ht.stopvote is increased
	require.Equal(t, currView, node0.Peer.GetHTStopVote())
	require.Equal(t, currView, node1.Peer.GetHTStopVote())
	require.Equal(t, currView, node2.Peer.GetHTStopVote())
	require.Equal(t, currView, node3.Peer.GetHTStopVote())

	//2. broadcast hs.TimeoutMsg (send timeout msg to other known peers)
	n1Outs := node1.GetOuts()
	require.LessOrEqual(t, 4, len(n1Outs))
	n0Outs := node0.GetOuts()
	require.LessOrEqual(t, 4, len(n0Outs))
	n2Outs := node2.GetOuts()
	require.LessOrEqual(t, 4, len(n2Outs))
	n3Outs := node3.GetOuts()
	require.LessOrEqual(t, 4, len(n3Outs))
	//3. sync timeout map is updated with one
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node2.Peer.GetHTID()))
	require.Equal(t, true, node0.Peer.CheckSyncTimeoutMap(currView, node3.Peer.GetHTID()))

	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node2.Peer.GetHTID()))
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node3.Peer.GetHTID()))

	require.Equal(t, true, node2.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
	require.Equal(t, true, node2.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node2.Peer.CheckSyncTimeoutMap(currView, node2.Peer.GetHTID()))
	require.Equal(t, true, node2.Peer.CheckSyncTimeoutMap(currView, node3.Peer.GetHTID()))

	require.Equal(t, true, node3.Peer.CheckSyncTimeoutMap(currView, node0.Peer.GetHTID()))
	require.Equal(t, true, node3.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
	require.Equal(t, true, node3.Peer.CheckSyncTimeoutMap(currView, node2.Peer.GetHTID()))
	require.Equal(t, true, node3.Peer.CheckSyncTimeoutMap(currView, node3.Peer.GetHTID()))
}

// Test_HT_LocalTimeout (Test 1): test when local timeout
func Test_HT_LocalTimeout(t *testing.T) {
	transp := channel.NewTransport()
	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
		defer nodes[i].Stop()
	}

	node0 := nodes[0]
	node1 := nodes[1]
	node1.AddPeer(node0.GetAddr())

	currView := node1.Peer.GetSyncView()

	require.Equal(t, hs.View(0), node1.Peer.GetHTStopVote())

	//start timer and wait long enough (> view duration)
	node1.Peer.StartSyncTimer()
	time.Sleep(time.Second * 6)

	// after timeout:
	//1. ht.stopvote is increased
	require.Equal(t, currView, node1.Peer.GetHTStopVote())
	//2. broadcast hs.TimeoutMsg
	n1Outs := node1.GetOuts()
	require.Equal(t, 1, len(n1Outs))
	//3. sync timeout map is updated with one
	require.Equal(t, true, node1.Peer.CheckSyncTimeoutMap(currView, node1.Peer.GetHTID()))
}

// Test_HT_AdvanceTC (Test 4.b & 3): test when reiceiving a quorum of timeout msg (TC)
func Test_HT_AdvanceTC(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
		defer nodes[i].Stop()
	}

	node0 := nodes[0]
	node1 := nodes[1]
	node2 := nodes[2]
	node3 := nodes[3]
	node1.AddPeer(node0.GetAddr())
	node1.AddPeer(node2.GetAddr())
	node1.AddPeer(node3.GetAddr())

	// create TC for a quorum of timeout smg
	fakeViewNum := 9

	timeoutList := make([]hs.TimeoutMsg, 0, nrNodes-int((nrNodes-1)/3))
	for i := 0; i < nrNodes-int((nrNodes-1)/3); i++ {
		sig, err := nodes[i].Peer.SignMsg(hs.View(fakeViewNum).ToBytes())
		require.NoError(t, err)
		timeoutMsg := hs.TimeoutMsg{
			ID:            hs.ID(i),
			View:          hs.View(fakeViewNum),
			SyncInfo:      hs.NewSyncInfo(),
			ViewSignature: sig,
		}
		timeoutList = append(timeoutList, timeoutMsg)
	}
	tc, err := node0.Peer.CreateTC(hs.View(fakeViewNum), timeoutList)
	require.NoError(t, err)

	// call AdvanceView
	err = node1.Peer.TestAdvanceView(hs.NewSyncInfo().WithTC(tc))
	require.NoError(t, err)

	time.Sleep(time.Second * 3)

	// synchronizer must have the same view number as fakeViewNum + 1
	// since received a valid TC for the first time
	require.Equal(t, hs.View(fakeViewNum+1), node1.Peer.GetSyncView())

	// synchronizer must have the latest TC
	require.Equal(t, hs.View(fakeViewNum), node1.Peer.GetSyncHighTC().View())
	require.Equal(t, tc.Signature(), node1.Peer.GetSyncHighTC().Signature())

	// synchronizer must have sent a latest newview msg to next leader in a private msg
	//due to the rest of nodes are disabled, node may retry
	//but there must be "newviewmsg" wrapped in the outgoing pkg.Msg.Payload
	n1Outs := node1.GetOuts()
	require.LessOrEqual(t, 1, len(n1Outs))
	j, _ := n1Outs[0].Msg.Payload.MarshalJSON()
	require.Equal(t, true, strings.Contains(string(j), "newviewmsg"))

}

// Test_HT_AdvanceQC (Test 4.a & 4.c & 3): test when reiceiving a quorum of vote msg (QC)
func Test_HT_Advance_QC(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
		defer nodes[i].Stop()
	}

	node0 := nodes[0]
	node1 := nodes[1]
	node2 := nodes[2]
	node3 := nodes[3]
	node1.AddPeer(node0.GetAddr())
	node1.AddPeer(node2.GetAddr())
	node1.AddPeer(node3.GetAddr())

	currView := node1.Peer.GetSyncView()
	votes := make([]hs.PartialCert, 0, nrNodes-int((nrNodes-1)/3))
	qc, err := node1.Peer.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)
	bl := hs.NewBlock(
		qc.BlockHash(),
		qc,
		"TESTCMD",
		currView,
		node1.Peer.GetHTID(),
	)
	node1.Peer.InsertBlock(bl)
	for i := 0; i < nrNodes-int((nrNodes-1)/3); i++ {
		pc, err := nodes[i].Peer.CreatePartialCert(bl)
		require.NoError(t, err)
		votes = append(votes, pc)
	}

	qc, err = node1.Peer.CreateQC(bl, votes)
	require.NoError(t, err)

	// call AdvanceView
	err = node1.Peer.TestAdvanceView(hs.NewSyncInfo().WithQC(qc))
	require.NoError(t, err)

	time.Sleep(time.Second * 3)

	// synchronizer must have increased the view number by 1
	// since received a valid QC for the first time
	require.Equal(t, currView+1, node1.Peer.GetSyncView())

	// synchronizer must have the latest TC
	require.Equal(t, currView, node1.Peer.GetSyncHighQC().View())
	require.Equal(t, qc.Signature(), node1.Peer.GetSyncHighQC().Signature())

	// synchronizer must have sent a latest newview msg to next leader
	//due to the rest of nodes are disabled, node may retry
	//but there must be "propose" wrapped in the outgoing pkg.Msg.Payload since the next leader is node1 itself
	n1Outs := node1.GetOuts()
	require.LessOrEqual(t, 1, len(n1Outs))
	rumor := z.GetRumor(t, n1Outs[0].Msg)
	proposeMsg := z.GetHSPropose(t, rumor.Rumors[0].Msg)
	require.Equal(t, hs.ID(1), proposeMsg.ID)
	require.Equal(t, hs.ID(currView), node1.Peer.GetNextLeader(currView+1))
}
