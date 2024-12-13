// Package crypto provides implementations of the Crypto interface.
package crypto

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
)

type crypto struct {
	blockChain    hs.BlockChain
	configuration hs.Configuration

	modules.CryptoBase
}

// New returns a new implementation of the Crypto interface. It will use the given CryptoBase to create and verify
// signatures.
func New(impl modules.CryptoBase) modules.Crypto {
	return &crypto{CryptoBase: impl}
}

func (c *crypto) Init(bc hs.BlockChain, conf hs.Configuration) {
	c.blockChain = bc
	c.configuration = conf
}

// CreatePartialCert signs a single block and returns the partial certificate.
func (c crypto) CreatePartialCert(block *hs.Block) (cert hs.PartialCert, err error) {
	sig, err := c.Sign(block.ToBytes())
	if err != nil {
		return hs.PartialCert{}, err
	}
	return hs.NewPartialCert(sig, block.Hash()), nil
}

// CreateQuorumCert creates a quorum certificate from a list of partial certificates.
func (c crypto) CreateQuorumCert(block *hs.Block, signatures []hs.PartialCert) (cert hs.QuorumCert, err error) {
	// genesis QC is always valid.
	if block.Hash() == hs.GetGenesis().Hash() {
		return hs.NewQuorumCert(nil, 0, hs.GetGenesis().Hash()), nil
	}
	sigs := make([]hs.QuorumSignature, 0, len(signatures))
	for _, sig := range signatures {
		sigs = append(sigs, sig.Signature())
	}
	sig, err := c.Combine(sigs...)
	if err != nil {
		return hs.QuorumCert{}, err
	}
	return hs.NewQuorumCert(sig, block.View(), block.Hash()), nil
}

// CreateTimeoutCert creates a timeout certificate from a list of timeout messages.
func (c crypto) CreateTimeoutCert(view hs.View, timeouts []hs.TimeoutMsg) (cert hs.TimeoutCert, err error) {
	// view 0 is always valid.
	if view == 0 {
		return hs.NewTimeoutCert(nil, 0), nil
	}
	sigs := make([]hs.QuorumSignature, 0, len(timeouts))
	for _, timeout := range timeouts {
		sigs = append(sigs, timeout.ViewSignature)
	}
	sig, err := c.Combine(sigs...)
	if err != nil {
		return hs.TimeoutCert{}, err
	}
	return hs.NewTimeoutCert(sig, view), nil
}

// CreateAggregateQC creates an AggregateQC from the given timeout messages.
func (c crypto) CreateAggregateQC(view hs.View, timeouts []hs.TimeoutMsg) (aggQC hs.AggregateQC, err error) {
	qcs := make(map[hs.ID]hs.QuorumCert)
	sigs := make([]hs.QuorumSignature, 0, len(timeouts))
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
		return hs.AggregateQC{}, err
	}
	return hs.NewAggregateQC(qcs, sig, view), nil
}

// VerifyPartialCert verifies a single partial certificate.
func (c crypto) VerifyPartialCert(cert hs.PartialCert) bool {
	block, ok := c.blockChain.LocalGet(cert.BlockHash())
	if !ok {
		return false
	}
	return c.Verify(cert.Signature(), block.ToBytes())
}

// VerifyQuorumCert verifies a quorum certificate.
func (c crypto) VerifyQuorumCert(qc hs.QuorumCert) bool {
	// genesis QC is always valid.
	if qc.BlockHash() == hs.GetGenesis().Hash() {
		return true
	}
	if qc.Signature().Participants().Len() < c.configuration.Quorum {
		return false
	}
	block, ok := c.blockChain.LocalGet(qc.BlockHash())
	if !ok {
		return false
	}
	return c.Verify(qc.Signature(), block.ToBytes())
}

// VerifyTimeoutCert verifies a timeout certificate.
func (c crypto) VerifyTimeoutCert(tc hs.TimeoutCert) bool {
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
func (c crypto) VerifyAggregateQC(aggQC hs.AggregateQC) (highQC hs.QuorumCert, ok bool) {
	messages := make(map[hs.ID][]byte)
	for id, qc := range aggQC.QCs() {
		if highQC.View() < qc.View() || highQC == (hs.QuorumCert{}) {
			highQC = qc
		}
		// reconstruct the TimeoutMsg to get the hash
		messages[id] = hs.TimeoutMsg{
			ID:       id,
			View:     aggQC.View(),
			SyncInfo: hs.NewSyncInfo().WithQC(qc),
		}.ToBytes()
	}
	if aggQC.Sig().Participants().Len() < c.configuration.Quorum {
		return hs.QuorumCert{}, false
	}
	// both the batched aggQC signatures and the highQC must be verified
	if c.BatchVerify(aggQC.Sig(), messages) && c.VerifyQuorumCert(highQC) {
		return highQC, true
	}
	return hs.QuorumCert{}, false
}
