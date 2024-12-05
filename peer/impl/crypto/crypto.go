// Package crypto provides implementations of the Crypto interface.
package crypto

import (
	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)

type crypto struct {
	blockChain    modules.BlockChain
	configuration peer.HotstuffConfiguration

	modules.CryptoBase
}

// New returns a new implementation of the Crypto interface. It will use the given CryptoBase to create and verify
// signatures.
func New(impl modules.CryptoBase) modules.Crypto {
	return &crypto{CryptoBase: impl}
}

// CreatePartialCert signs a single block and returns the partial certificate.
func (c crypto) CreatePartialCert(block *types.Block) (cert types.PartialCert, err error) {
	sig, err := c.Sign(block.ToBytes())
	if err != nil {
		return types.PartialCert{}, err
	}
	return types.NewPartialCert(sig, block.Hash()), nil
}

// CreateQuorumCert creates a quorum certificate from a list of partial certificates.
func (c crypto) CreateQuorumCert(block *types.Block, signatures []types.PartialCert) (cert types.QuorumCert, err error) {
	// genesis QC is always valid.
	if block.Hash() == peer.GetGenesis().Hash() {
		return types.NewQuorumCert(nil, 0, peer.GetGenesis().Hash()), nil
	}
	sigs := make([]types.QuorumSignature, 0, len(signatures))
	for _, sig := range signatures {
		sigs = append(sigs, sig.Signature())
	}
	sig, err := c.Combine(sigs...)
	if err != nil {
		return types.QuorumCert{}, err
	}
	return types.NewQuorumCert(sig, block.View(), block.Hash()), nil
}

// CreateTimeoutCert creates a timeout certificate from a list of timeout messages.
func (c crypto) CreateTimeoutCert(view types.View, timeouts []types.HSTimeoutMsg) (cert types.TimeoutCert, err error) {
	// view 0 is always valid.
	if view == 0 {
		return types.NewTimeoutCert(nil, 0), nil
	}
	sigs := make([]types.QuorumSignature, 0, len(timeouts))
	for _, timeout := range timeouts {
		sigs = append(sigs, timeout.ViewSignature)
	}
	sig, err := c.Combine(sigs...)
	if err != nil {
		return types.TimeoutCert{}, err
	}
	return types.NewTimeoutCert(sig, view), nil
}

// CreateAggregateQC creates an AggregateQC from the given timeout messages.
func (c crypto) CreateAggregateQC(view types.View, timeouts []types.HSTimeoutMsg) (aggQC types.AggregateQC, err error) {
	qcs := make(map[types.ID]types.QuorumCert)
	sigs := make([]types.QuorumSignature, 0, len(timeouts))
	for _, timeout := range timeouts {
		if qc, ok := timeout.SyncInfo.QC(); ok {
			qcs[timeout.ID] = qc
		}
		if timeout.MsgSignature != nil {
			sigs = append(sigs, timeout.MsgSignature)
		}
	}
	sig, err := c.Combine(sigs...)
	if err != nil {
		return types.AggregateQC{}, err
	}
	return types.NewAggregateQC(qcs, sig, view), nil
}

// VerifyPartialCert verifies a single partial certificate.
func (c crypto) VerifyPartialCert(cert types.PartialCert) bool {
	block, ok := c.blockChain.Get(cert.BlockHash())
	if !ok {
		return false
	}
	return c.Verify(cert.Signature(), block.ToBytes())
}

// VerifyQuorumCert verifies a quorum certificate.
func (c crypto) VerifyQuorumCert(qc types.QuorumCert) bool {
	// genesis QC is always valid.
	if qc.BlockHash() == peer.GetGenesis().Hash() {
		return true
	}
	if qc.Signature().Participants().Len() < c.configuration.Quorum {
		return false
	}
	block, ok := c.blockChain.Get(qc.BlockHash())
	if !ok {
		return false
	}
	return c.Verify(qc.Signature(), block.ToBytes())
}

// VerifyTimeoutCert verifies a timeout certificate.
func (c crypto) VerifyTimeoutCert(tc types.TimeoutCert) bool {
	// view 0 TC is always valid.
	if tc.View() == 0 {
		return true
	}
	if tc.Signature().Participants().Len() < c.configuration.Quorum {
		return false
	}
	return c.Verify(tc.Signature(), tc.View().ToBytes())
}

// VerifyAggregateQC verifies the AggregateQC and returns the highQC, if valid.
func (c crypto) VerifyAggregateQC(aggQC types.AggregateQC) (highQC types.QuorumCert, ok bool) {
	messages := make(map[types.ID][]byte)
	for id, qc := range aggQC.QCs() {
		if highQC.View() < qc.View() || highQC == (types.QuorumCert{}) {
			highQC = qc
		}
		// reconstruct the TimeoutMsg to get the hash
		messages[id] = types.HSTimeoutMsg{
			ID:       id,
			View:     aggQC.View(),
			SyncInfo: types.NewSyncInfo().WithQC(qc),
		}.ToBytes()
	}
	if aggQC.Sig().Participants().Len() < c.configuration.Quorum {
		return types.QuorumCert{}, false
	}
	// both the batched aggQC signatures and the highQC must be verified
	if c.BatchVerify(aggQC.Sig(), messages) && c.VerifyQuorumCert(highQC) {
		return highQC, true
	}
	return types.QuorumCert{}, false
}
