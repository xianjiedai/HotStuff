package hotstuff

import (
	"bytes"
	"fmt"

	"go.dedis.ch/cs438/types"
)

// -----------------------------------------------------------------------------
// ProposeMsg

// NewEmpty implements types.Message.
func (p ProposeMsg) NewEmpty() types.Message {
	return &ProposeMsg{}
}

// Name implements types.Message.
func (p ProposeMsg) Name() string {
	return "propose"
}

// String implements types.Message.
func (p ProposeMsg) String() string {
	return fmt.Sprintf("ID %d, %s, AggQC: %v", p.ID, p.Block, p.AggregateQC != nil)
}

// HTML implements types.Message.
func (p ProposeMsg) HTML() string {
	return p.String()
}

// -----------------------------------------------------------------------------
// VoteMsg

// NewEmpty implements types.Message.
func (m VoteMsg) NewEmpty() types.Message {
	return &VoteMsg{}
}

// Name implements types.Message.
func (m VoteMsg) Name() string {
	return "vote"
}

// String implements types.Message.
func (m VoteMsg) String() string {
	return fmt.Sprintf("ID %d", m.ID)
}

// HTML implements types.Message.
func (m VoteMsg) HTML() string {
	return m.String()
}

// -----------------------------------------------------------------------------
// TimeoutMsg

// NewEmpty implements types.Message.
func (m TimeoutMsg) NewEmpty() types.Message {
	return &TimeoutMsg{}
}

// Name implements types.Message.
func (m TimeoutMsg) Name() string {
	return "timeout"
}

// String implements types.Message.
func (m TimeoutMsg) String() string {
	return fmt.Sprintf("ID: %d, View: %d, SyncInfo: %v", m.ID, m.View, m.SyncInfo)
}

// HTML implements types.Message.
func (m TimeoutMsg) HTML() string {
	return m.String()
}

// ToBytes returns a byte form of the timeout message.
func (timeout TimeoutMsg) ToBytes() []byte {
	var b bytes.Buffer
	_, _ = b.Write(timeout.ID.ToBytes())
	_, _ = b.Write(timeout.View.ToBytes())
	if qc, ok := timeout.SyncInfo.QC(); ok {
		_, _ = b.Write(qc.ToBytes())
	}
	return b.Bytes()
}

// -----------------------------------------------------------------------------
// NewViewMsg

// NewEmpty implements types.Message.
func (m NewViewMsg) NewEmpty() types.Message {
	return &NewViewMsg{}
}

// Name implements types.Message.
func (m NewViewMsg) Name() string {
	return "newviewmsg"
}

// String implements types.Message.
func (m NewViewMsg) String() string {
	return fmt.Sprintf("ID: %d, SyncInfo: %v", m.ID, m.SyncInfo)
}

// HTML implements types.Message.
func (m NewViewMsg) HTML() string {
	return m.String()
}
