package modules

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
)

// Module interfaces

// LeaderRotation implements a leader rotation scheme.
type LeaderRotation interface {
	// GetLeader returns the id of the leader in the given view.
	GetLeader(hs.View) hs.ID
}
