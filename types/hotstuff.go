package types

import (
	"bytes"
	"fmt"
)

// -----------------------------------------------------------------------------
// HSProposeMsg

// NewEmpty implements types.Message.
func (p HSProposeMsg) NewEmpty() Message {
	return &HSProposeMsg{}
}

// Name implements types.Message.
func (p HSProposeMsg) Name() string {
	return "hspropose"
}

// String implements types.Message.
func (p HSProposeMsg) String() string {
	return fmt.Sprintf("ID %d, %s, AggQC: %v", p.ID, p.Block, p.AggregateQC != nil)
}

// HTML implements types.Message.
func (p HSProposeMsg) HTML() string {
	return p.String()
}

// -----------------------------------------------------------------------------
// HSVoteMsg

// NewEmpty implements types.Message.
func (m HSVoteMsg) NewEmpty() Message {
	return &HSVoteMsg{}
}

// Name implements types.Message.
func (m HSVoteMsg) Name() string {
	return "hsvote"
}

// String implements types.Message.
func (m HSVoteMsg) String() string {
	return fmt.Sprintf("ID %d", m.ID)
}

// HTML implements types.Message.
func (m HSVoteMsg) HTML() string {
	return m.String()
}

// -----------------------------------------------------------------------------
// HSTimeoutMsg

// NewEmpty implements types.Message.
func (m HSTimeoutMsg) NewEmpty() Message {
	return &HSTimeoutMsg{}
}

// Name implements types.Message.
func (m HSTimeoutMsg) Name() string {
	return "hstimeout"
}

// String implements types.Message.
func (m HSTimeoutMsg) String() string {
	return fmt.Sprintf("ID: %d, View: %d, SyncInfo: %v", m.ID, m.View, m.SyncInfo)
}

// HTML implements types.Message.
func (m HSTimeoutMsg) HTML() string {
	return m.String()
}

// ToBytes returns a byte form of the timeout message.
func (timeout HSTimeoutMsg) ToBytes() []byte {
	var b bytes.Buffer
	_, _ = b.Write(timeout.ID.ToBytes())
	_, _ = b.Write(timeout.View.ToBytes())
	if qc, ok := timeout.SyncInfo.QC(); ok {
		_, _ = b.Write(qc.ToBytes())
	}
	return b.Bytes()
}

// -----------------------------------------------------------------------------
// HSNewViewMsg

// NewEmpty implements types.Message.
func (m HSNewViewMsg) NewEmpty() Message {
	return &HSNewViewMsg{}
}

// Name implements types.Message.
func (m HSNewViewMsg) Name() string {
	return "hsnewviewmsg"
}

// String implements types.Message.
func (m HSNewViewMsg) String() string {
	return fmt.Sprintf("ID: %d, SyncInfo: %v", m.ID, m.SyncInfo)
}

// HTML implements types.Message.
func (m HSNewViewMsg) HTML() string {
	return m.String()
}
