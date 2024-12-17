package unit

import (
	"go.dedis.ch/cs438/peer/hotstuff/serde"
	"go.dedis.ch/cs438/transport"
	"go.dedis.ch/cs438/types"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	z "go.dedis.ch/cs438/internal/testing"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/transport/channel"
)

/*
a proper leader should broadcast a proposal msg and local processit;
then send a vote msg to the next leader
*/
func Test_Hotstuff_LeaderSendProposeMsg(t *testing.T) {
	leaderID := 0

	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)

	leader := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", leaderID, hotstuffConf, z.WithAutostart(false))

	follower, err := transp.CreateSocket("127.0.0.1:0")
	require.NoError(t, err)

	leader.AddPeer(follower.GetAddress())

	leader.Start()
	defer leader.Stop()

	time.Sleep(time.Second)

	n1Outs := leader.GetOuts()

	time.Sleep(time.Millisecond * 200)

	// we expect two messages
	// 1) rumor(propose) by the leader
	// 2) rumor(private(vote)) by the leader for itself
	require.Equal(t, 2, len(n1Outs))
	rumor := z.GetRumor(t, n1Outs[0].Msg)
	require.Equal(t, 1, len(rumor.Rumors))
	propose := z.GetHSPropose(t, rumor.Rumors[0].Msg)
	require.Equal(t, hs.ID(0), propose.ID)
	require.Equal(t, hs.View(1), propose.Block.View())
	require.Equal(t, hs.GetGenesis().Hash(), propose.Block.Parent())
	require.Equal(t, hs.ID(0), propose.Block.Proposer())
	require.NotNil(t, propose.Block.QuorumCert())
	require.Nil(t, propose.AggregateQC)

	rumor2 := z.GetRumor(t, n1Outs[1].Msg)
	require.Equal(t, 1, len(rumor2.Rumors))
	private := z.GetPrivate(t, rumor2.Rumors[0].Msg)
	vote := z.GetHSVote(t, private.Msg)

	// leader must send vote to next leader
	require.Contains(t, private.Recipients, strconv.Itoa(leaderID+1))
	// leader must have voted for itself
	require.Equal(t, vote.ID, hs.ID(leaderID))
}

func Test_Hotstuff2_LeaderSendProposeMsg(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	leader := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAutostart(false), z.WithHotstuffUseTwoChain(true))

	follower, err := transp.CreateSocket("127.0.0.1:0")
	require.NoError(t, err)

	leader.AddPeer(follower.GetAddress())

	leader.Start()
	defer leader.Stop()

	time.Sleep(time.Second)

	n1Outs := leader.GetOuts()

	time.Sleep(time.Second)

	// we expect a propose and a vote for itself
	require.Equal(t, 2, len(n1Outs))
	rumor := z.GetRumor(t, n1Outs[0].Msg)
	require.Equal(t, 1, len(rumor.Rumors))
	propose := z.GetHSPropose(t, rumor.Rumors[0].Msg)
	require.Equal(t, hs.ID(0), propose.ID)
	require.Equal(t, hs.View(1), propose.Block.View())
	require.Equal(t, hs.GetGenesis().Hash(), propose.Block.Parent())
	require.Equal(t, hs.ID(0), propose.Block.Proposer())
	require.NotEqual(t, nil, propose.Block.QuorumCert())
	require.NotEqual(t, nil, propose.AggregateQC)

	rumor2 := z.GetRumor(t, n1Outs[1].Msg)
	require.Equal(t, 1, len(rumor2.Rumors))
	private := z.GetPrivate(t, rumor2.Rumors[0].Msg)
	vote := z.GetHSVote(t, private.Msg)
	require.Equal(t, vote.ID, hs.ID(0))
	require.Contains(t, private.Recipients, strconv.Itoa(1))
}

/*
active a node without autostart. The node should never send anything
*/
func Test_Hotstuff_NonLeaderDoesntSendProposeMsg(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	nonLeader := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))

	follower, err := transp.CreateSocket("127.0.0.1:0")
	require.NoError(t, err)

	nonLeader.AddPeer(follower.GetAddress())

	nonLeader.Start()
	defer nonLeader.Stop()

	time.Sleep(time.Second)

	n1Outs := nonLeader.GetOuts()

	time.Sleep(time.Second)

	require.Equal(t, 0, len(n1Outs))
}

func Test_Hotstuff_FollowerRespondsWithVote(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf)
	defer follower.Stop()
	// We never start the leader because we create the messages ourselves
	fakeLeader := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 0, hotstuffConf, z.WithAutostart(false))

	leader, err := z.NewSenderSocket(transp, "127.0.0.1:0")
	require.NoError(t, err)
	defer leader.Close()

	follower.AddPeer(leader.GetAddress())

	qc, err := fakeLeader.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)

	proposeMsg := hs.ProposeMsg{
		ID:          0,
		AggregateQC: nil,
		Block:       hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(0)),
	}
	serdePropose, err := serde.SerializeProposeMsg(proposeMsg)
	require.NoError(t, err)
	transpMsg, err := fakeLeader.GetRegistry().MarshalMessage(&serdePropose)
	require.NoError(t, err)

	header := transport.NewHeader(leader.GetAddress(), leader.GetAddress(), follower.GetAddr())

	packet := transport.Packet{
		Header: &header,
		Msg:    &transpMsg,
	}

	err = leader.Send(follower.GetAddr(), packet, 0)
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	n1Outs := follower.GetOuts()

	// TODO: Currently no response since the follower fails handling the packet
	require.Equal(t, 1, len(n1Outs))

	rumor := z.GetRumor(t, n1Outs[0].Msg)
	require.Equal(t, 1, len(rumor.Rumors))
	private := z.GetPrivate(t, rumor.Rumors[0].Msg)
	vote := z.GetHSVote(t, private.Msg)
	require.Equal(t, hs.ID(1), vote.ID)
	// require.Equal(t, hs.View(1), vote.View)
	cert := vote.PartialCert
	require.Equal(t, proposeMsg.Block.Hash(), cert.BlockHash())
	// TODO: Verify signature
	require.Equal(t, hs.ID(1), cert.Signer())

	// view is still at one since the follower did not receive a quorum
	require.Equal(t, hs.View(1), follower.GetSyncView())
}

func Test_Hotstuff_FollowerIgnoreProposalWithWrongSig(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	leader, err := z.NewSenderSocket(transp, "127.0.0.1:0")
	require.NoError(t, err)

	follower.AddPeer(leader.GetAddress())

	// We only start the follower and use the leader socket to send messages
	follower.Start()
	defer follower.Stop()

	qc, err := follower.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)

	// create a block with signature for Genesis but hash for parent of genesis -> wrong signature
	block := hs.NewBlock(hs.GetGenesis().Parent(), qc, "TEST_CMD", hs.View(1), hs.ID(0))

	proposeMsg := hs.ProposeMsg{
		ID:          0,
		AggregateQC: nil,
		Block:       block,
	}
	serdePropose, err := serde.SerializeProposeMsg(proposeMsg)
	require.NoError(t, err)
	transpMsg, err := follower.GetRegistry().MarshalMessage(&serdePropose)
	require.NoError(t, err)

	header := transport.NewHeader(leader.GetAddress(), leader.GetAddress(), follower.GetAddr())

	packet := transport.Packet{
		Header: &header,
		Msg:    &transpMsg,
	}

	err = leader.Send(follower.GetAddr(), packet, 0)
	require.NoError(t, err)

	time.Sleep(time.Second)

	n1Outs := follower.GetOuts()

	time.Sleep(time.Second)

	require.Equal(t, 0, len(n1Outs))
}

func Test_Hotstuff_FollowerIgnoreProposalWithWrongLeader(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	leader, err := z.NewSenderSocket(transp, "127.0.0.1:0")
	require.NoError(t, err)

	follower.AddPeer(leader.GetAddress())

	// We only start the follower and use the leader socket to send messages
	follower.Start()
	defer follower.Stop()

	qc, err := follower.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)

	// block is created by ID 1 but leader has ID 0
	block := hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(1))

	proposeMsg := hs.ProposeMsg{
		ID:          0,
		AggregateQC: nil,
		Block:       block,
	}
	serdePropose, err := serde.SerializeProposeMsg(proposeMsg)
	require.NoError(t, err)
	transpMsg, err := follower.GetRegistry().MarshalMessage(&serdePropose)
	require.NoError(t, err)

	header := transport.NewHeader(leader.GetAddress(), leader.GetAddress(), follower.GetAddr())

	packet := transport.Packet{
		Header: &header,
		Msg:    &transpMsg,
	}

	err = leader.Send(follower.GetAddr(), packet, 0)
	require.NoError(t, err)

	time.Sleep(time.Second)

	n1Outs := follower.GetOuts()

	time.Sleep(time.Second)

	require.Equal(t, 0, len(n1Outs))
}

func Test_Hotstuff_FollowerIgnoreProposalWithWrongLeader2(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	follower := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf, z.WithAutostart(false))
	leader, err := z.NewSenderSocket(transp, "127.0.0.1:0")
	require.NoError(t, err)

	follower.AddPeer(leader.GetAddress())

	// We only start the follower and use the leader socket to send messages
	follower.Start()
	defer follower.Stop()

	qc, err := follower.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)

	// Block is correct
	block := hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(0))

	proposeMsg := hs.ProposeMsg{
		// propose message not from leader
		ID:          1,
		AggregateQC: nil,
		Block:       block,
	}
	serdePropose, err := serde.SerializeProposeMsg(proposeMsg)
	require.NoError(t, err)
	transpMsg, err := follower.GetRegistry().MarshalMessage(&serdePropose)
	require.NoError(t, err)

	header := transport.NewHeader(leader.GetAddress(), leader.GetAddress(), follower.GetAddr())

	packet := transport.Packet{
		Header: &header,
		Msg:    &transpMsg,
	}

	err = leader.Send(follower.GetAddr(), packet, 0)
	require.NoError(t, err)

	time.Sleep(time.Second)

	n1Outs := follower.GetOuts()

	time.Sleep(time.Second)

	require.Equal(t, 0, len(n1Outs))
}

func Test_Hotstuff_LeaderAcceptVoteMsg(t *testing.T) {
	transp := channel.NewTransport()

	hotstuffConf := z.NewHotstuffTemplate(t, 2)
	// node1 comunicates with socket directly and socket creates responses with the help of "node0"
	node0 := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 0, hotstuffConf)
	node1 := z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", 1, hotstuffConf)

	socket, err := transp.CreateSocket("127.0.0.1:0")
	require.NoError(t, err)

	node1.AddPeer(socket.GetAddress())

	node1.Start()
	defer node1.Stop()

	qc, err := node0.CreateQC(hs.GetGenesis(), []hs.PartialCert{})
	require.NoError(t, err)

	block := hs.NewBlock(hs.GetGenesis().Hash(), qc, "TEST_CMD", hs.View(1), hs.ID(0))

	// insert the block already inside node1 to work with it
	node1.InsertBlock(block)

	// send first vote message from node0
	sendVoteMsg(t, node0, 0, node1, 1, socket, block, 1)

	time.Sleep(200 * time.Millisecond)

	// Should not respond to the first view message -> it is not a quorum
	responses := node1.GetOuts()
	require.Equal(t, 1, len(responses))
	z.GetAck(t, responses[0].Msg)

	// send second vote mesage from node1
	sendVoteMsg(t, node1, 1, node1, 1, socket, block, 2)

	time.Sleep(time.Second)

	// own view is advanced
	require.Equal(t, hs.View(2), node1.GetSyncView())

	responses = node1.GetOuts()
	require.Equal(t, 4, len(responses))

	// ack for first vote message
	z.GetAck(t, responses[0].Msg)

	// ack for seond vote message
	z.GetAck(t, responses[1].Msg)

	// propose of next view
	rumor := z.GetRumor(t, responses[2].Msg)
	propose := z.GetHSPropose(t, rumor.Rumors[0].Msg)

	require.Equal(t, hs.ID(1), propose.ID)
	require.Equal(t, hs.ID(1), propose.Block.Proposer())
	require.Equal(t, hs.View(2), propose.Block.View())
	require.Equal(t, block.Hash(), propose.Block.Parent())

	// vote of own propose message
	rumor = z.GetRumor(t, responses[3].Msg)
	private := z.GetPrivate(t, rumor.Rumors[0].Msg)
	vote := z.GetHSVote(t, private.Msg)

	require.Equal(t, hs.ID(1), vote.ID)
	require.Equal(t, hs.ID(1), vote.PartialCert.Signer())
}

func sendVoteMsg(t *testing.T, fromNode z.TestNode, fromId hs.ID, toNode z.TestNode, toID hs.ID, socket transport.ClosableSocket, block *hs.Block, rumorSeq int) {
	cert, err := fromNode.CreatePartialCert(block)
	require.NoError(t, err)

	voteMsg := hs.VoteMsg{
		ID:          fromId,
		PartialCert: cert,
		View:        fromNode.GetSyncView(),
	}

	serdeVote, err := serde.SerializeVoteMsg(voteMsg)
	require.NoError(t, err)
	voteTransport, err := fromNode.GetRegistry().MarshalMessage(&serdeVote)
	require.NoError(t, err)

	// send the vote message privatly
	privMsg := types.PrivateMessage{
		Recipients: map[string]struct{}{strconv.FormatUint(uint64(toID), 10): {}},
		Msg:        &voteTransport,
	}
	privTransport, err := fromNode.GetRegistry().MarshalMessage(&privMsg)
	require.NoError(t, err)

	rumorMsg := types.RumorsMessage{
		Rumors: []types.Rumor{{
			Origin:   socket.GetAddress(),
			Sequence: uint(rumorSeq),
			Msg:      &privTransport,
		}},
	}
	rumorTransport, err := fromNode.GetRegistry().MarshalMessage(&rumorMsg)
	require.NoError(t, err)

	header := transport.NewHeader(socket.GetAddress(), socket.GetAddress(), toNode.GetAddr())

	packet := transport.Packet{
		Header: &header,
		Msg:    &rumorTransport,
	}

	err = socket.Send(toNode.GetAddr(), packet, 0)
	require.NoError(t, err)
}

/*

func Test_Hotstuff_SendProposeMsg(t *testing.T) {
	transp := channel.NewTransport()

	nrNodes := 2
	nodes := make([]z.TestNode, nrNodes)
	hotstuffConf := z.NewHotstuffTemplate(t, nrNodes)
	for i := 0; i < nrNodes; i++ {
		nodes[i] = z.NewHotstuffTestNode(t, peerFac, transp, "127.0.0.1:0", i, hotstuffConf, z.WithAutostart(false))
	}

	node1 := nodes[0]
	node2 := nodes[1]

	node1.AddPeer(node2.GetAddr())

	node1.Start()
	defer node1.Stop()
	node2.Start()
	defer node2.Stop()

}

*/

// TODO implement other unit tests
