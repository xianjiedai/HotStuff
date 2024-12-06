package impl

import (
	"sync"

	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/crypto"
	"go.dedis.ch/cs438/peer/impl/crypto/bls12"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)


type Hotstuff struct {
	sync.RWMutex

	leader modules.LeaderRotation
	crypto modules.Crypto
}

func hotstuffInit(conf peer.Configuration) Hotstuff {
	return Hotstuff{
		leader: &ContantLeader{leader: 0},
		crypto: crypto.New(bls12.New()),
	}
}


type ContantLeader struct {
	modules.LeaderRotation
	leader types.ID
}

func (l *ContantLeader) GetLeader(types.View) types.ID{
	return l.leader
}

type RRLeader struct {
	modules.LeaderRotation
	n int
}

func (l *RRLeader) GetLeader(view types.View) types.ID{
	return types.ID(view % types.View(l.n));
}
