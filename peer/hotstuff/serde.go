package hotstuff

import (
	"fmt"

	"go.dedis.ch/cs438/types"
)

func (b *SerdeBlock) String() string {
	return fmt.Sprintf(
		"Block{ hash: %.6s parent: %.6s, proposer: %d, view: %d , cert: %v }",
		b.Hash.String(),
		b.Parent.String(),
		b.Proposer,
		b.View,
		b.Cert,
	)
}



// -----------------------------------------------------------------------------
// SerdeProposeMsg

// NewEmpty implements types.Message.
func (p SerdeProposeMsg) NewEmpty() types.Message {
	return &SerdeProposeMsg{}
}

// Name implements types.Message.
func (p SerdeProposeMsg) Name() string {
	return "propose"
}

// String implements types.Message.
func (p SerdeProposeMsg) String() string {
	return fmt.Sprintf("ID %d, %s, AggQC: %v", p.ID, &p.Block, p.AggregateQC != nil)
}

// HTML implements types.Message.
func (p SerdeProposeMsg) HTML() string {
	return p.String()
}

// -----------------------------------------------------------------------------
// SerdeVoteMsg

// NewEmpty implements types.Message.
func (m SerdeVoteMsg) NewEmpty() types.Message {
	return &SerdeVoteMsg{}
}

// Name implements types.Message.
func (m SerdeVoteMsg) Name() string {
	return "vote"
}

// String implements types.Message.
func (m SerdeVoteMsg) String() string {
	return fmt.Sprintf("ID %d", m.ID)
}

// HTML implements types.Message.
func (m SerdeVoteMsg) HTML() string {
	return m.String()
}

// -----------------------------------------------------------------------------
// SerdeTimeoutMsg

// NewEmpty implements types.Message.
func (m SerdeTimeoutMsg) NewEmpty() types.Message {
	return &SerdeTimeoutMsg{}
}

// Name implements types.Message.
func (m SerdeTimeoutMsg) Name() string {
	return "timeout"
}

// String implements types.Message.
func (m SerdeTimeoutMsg) String() string {
	return fmt.Sprintf("ID: %d, View: %d, SyncInfo: %v", m.ID, m.View, m.SyncInfo)
}

// HTML implements types.Message.
func (m SerdeTimeoutMsg) HTML() string {
	return m.String()
}


// -----------------------------------------------------------------------------
// SerdeNewViewMsg

// NewEmpty implements types.Message.
func (m SerdeNewViewMsg) NewEmpty() types.Message {
	return &SerdeNewViewMsg{}
}

// Name implements types.Message.
func (m SerdeNewViewMsg) Name() string {
	return "SerdeNewViewMsg"
}

// String implements types.Message.
func (m SerdeNewViewMsg) String() string {
	return fmt.Sprintf("ID: %d, SyncInfo: %v", m.ID, m.SyncInfo)
}

// HTML implements types.Message.
func (m SerdeNewViewMsg) HTML() string {
	return m.String()
}
