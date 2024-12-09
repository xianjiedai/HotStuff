package unit

import (
	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	"go.dedis.ch/cs438/transport/channel"
	"go.dedis.ch/cs438/types"
	"testing"
	"time"
)

/*
1. local timer timeout will call OnLocalTimeout:
	1.1 types.HSTimeoutMsg is broadcast (GetOuts())
	1.2 s.timeouts[timeout.View] is updated by 1 & only 1 types.HSTimeoutMsg
	1.3 s.View() is increased
	1.4 types.PrivateMessage{types.HSNewViewMsg} is sent to the next leader

2. upon receiving one/quorum types.HSTimeoutMsg from others:
	<one ~ quorum-1>
		2.1 OnRemoteTimeout is called
		2.2 s.timeouts[timeout.View] is updated by 1 & only 1 types.HSTimeoutMsg
		2.3 s.View() is increased
		2.4 types.PrivateMessage{types.HSNewViewMsg} is sent to the next leader
	<quorum ~ n>
		2.5 s.timeouts[timeout.View] is updated by a quorum of types.HSTimeoutMsg
		2.3 highTC is updated
		2.4 check INs & OUTs (no newView is sent)

3. upon receiving newView Msg:
	3.1 check TC & QC update
	3.2 check viewNum update
	if I am the leader:
		3.3 call consensus.Propose()
	if not:
		3.4 send new leader a HSNewViewMsg wrapped in PrivateMessage

4. QC verify
5. TC verify

6. Advance view with TC/QC, caused by:
	a. receiving a quorum of votes (QC)
	b. reiceiving a quorum of timeout msg (TC)
	c. committing more than one block / receiving a poposal with #view > s.View()+1 (in catch-up mode)
		when receiving a proposal, advance view to the latest
*/

// Test_HT_AdvanceTC: test when reiceiving a quorum of timeout msg (TC)
func Test_HT_AdvanceTC(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 4
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] =
			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf)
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
	fakeViewNum := 8

	timeoutList := make([]types.HSTimeoutMsg, 0, uint(nrNodes-(nrNodes-1)/3))
	for i := 0; i < nrNodes; i++ {
		sig, err := nodes[i].Peer.SignMsg(types.View(fakeViewNum).ToBytes())
		require.NoError(t, err)
		timeoutMsg := types.HSTimeoutMsg{
			ID:            types.ID(i),
			View:          types.View(fakeViewNum),
			SyncInfo:      types.NewSyncInfo(),
			ViewSignature: sig,
		}
		timeoutList = append(timeoutList, timeoutMsg)
	}
	tc, err := node0.Peer.CreateTC(types.View(fakeViewNum), timeoutList)
	require.NoError(t, err)

	// call AdvanceView
	err = node1.Peer.TestAdvanceView(types.NewSyncInfo().WithTC(tc))
	require.NoError(t, err)

	time.Sleep(time.Second * 2)

	// synchronizer must have the same view number as fakeViewNum + 1
	// since received a valid TC for the first time
	require.Equal(t, types.View(fakeViewNum+1), node1.Peer.GetSyncView())

	// synchronizer must have the latest TC
	require.Equal(t, types.View(fakeViewNum), node1.Peer.GetSyncHighTC().View())
	require.Equal(t, tc.Signature(), node1.Peer.GetSyncHighTC().Signature())

	// synchronizer must have sent a latest newview msg to next leader
	n1Outs := node1.GetOuts()
	require.LessOrEqual(t, 1, len(n1Outs))
	require.Equal(t, types.ID(1), node1.Peer.GetNextLeader(types.View(fakeViewNum+1)))

}

//func Test_HT_Advance_QC(t *testing.T) {
//	transp := channel.NewTransport()
//
//	nrNodes := 4
//	nodes := make([]z.TestNode, nrNodes)
//	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
//	for i := 0; i < nrNodes; i++ {
//		nodes[i] =
//			z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf)
//		defer nodes[i].Stop()
//	}
//
//	node0 := nodes[0]
//	node1 := nodes[1]
//	node2 := nodes[2]
//	node3 := nodes[3]
//	node1.AddPeer(node0.GetAddr())
//	node1.AddPeer(node2.GetAddr())
//	node1.AddPeer(node3.GetAddr())
//
//	// create TC for a quorum of timeout smg
//	fakeViewNum := 8
//
//	timeoutList := make([]types.HSTimeoutMsg, 0, uint(nrNodes-(nrNodes-1)/3))
//	for i := 0; i < nrNodes; i++ {
//		sig, err := nodes[i].Peer.SignMsg(types.View(fakeViewNum).ToBytes())
//		require.NoError(t, err)
//		timeoutMsg := types.HSTimeoutMsg{
//			ID:            types.ID(i),
//			View:          types.View(fakeViewNum),
//			SyncInfo:      types.NewSyncInfo(),
//			ViewSignature: sig,
//		}
//		timeoutList = append(timeoutList, timeoutMsg)
//	}
//	tc, err := node0.Peer.CreateTC(types.View(fakeViewNum), timeoutList)
//	require.NoError(t, err)
//
//	// call AdvanceView
//	err = node1.Peer.TestAdvanceView(types.NewSyncInfo().WithTC(tc))
//	require.NoError(t, err)
//
//	time.Sleep(time.Second * 2)
//
//	// synchronizer must have the same view number as fakeViewNum + 1
//	// since received a valid TC for the first time
//	require.Equal(t, types.View(fakeViewNum+1), node1.Peer.GetSyncView())
//
//	// synchronizer must have the latest TC
//	require.Equal(t, types.View(fakeViewNum), node1.Peer.GetSyncHighTC().View())
//	require.Equal(t, tc.Signature(), node1.Peer.GetSyncHighTC().Signature())
//
//	// synchronizer must have sent a latest newview msg to next leader
//	n1Outs := node1.GetOuts()
//	require.LessOrEqual(t, 1, len(n1Outs))
//	require.Equal(t, types.ID(1), node1.Peer.GetNextLeader(types.View(fakeViewNum+1)))
//}
