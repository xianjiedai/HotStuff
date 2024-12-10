package modules

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
)

// CryptoBase provides the basic cryptographic methods needed to create, verify, and combine signatures.
type CryptoBase interface {
	// Sign creates a cryptographic signature of the given message.
	Sign(message []byte) (signature hs.QuorumSignature, err error)
	// Combine combines multiple signatures into a single signature.
	Combine(signatures ...hs.QuorumSignature) (signature hs.QuorumSignature, err error)
	// Verify verifies the given quorum signature against the message.
	Verify(signature hs.QuorumSignature, message []byte) bool
	// BatchVerify verifies the given quorum signature against the batch of messages.
	BatchVerify(signature hs.QuorumSignature, batch map[hs.ID][]byte) bool
}

// Crypto implements the methods required to create and verify signatures and certificates.
// This is a higher level interface that is implemented by the crypto package itself.
type Crypto interface {
	CryptoBase
	// CreatePartialCert signs a single block and returns the partial certificate.
	CreatePartialCert(block *hs.Block) (cert hs.PartialCert, err error)
	// CreateQuorumCert creates a quorum certificate from a list of partial certificates.
	CreateQuorumCert(block *hs.Block, signatures []hs.PartialCert) (cert hs.QuorumCert, err error)
	// CreateTimeoutCert creates a timeout certificate from a list of timeout messages.
	CreateTimeoutCert(view hs.View, timeouts []hs.TimeoutMsg) (cert hs.TimeoutCert, err error)
	// CreateAggregateQC creates an AggregateQC from the given timeout messages.
	CreateAggregateQC(view hs.View, timeouts []hs.TimeoutMsg) (aggQC hs.AggregateQC, err error)
	// VerifyPartialCert verifies a single partial certificate.
	VerifyPartialCert(cert hs.PartialCert) bool
	// VerifyQuorumCert verifies a quorum certificate.
	VerifyQuorumCert(qc hs.QuorumCert) bool
	// VerifyTimeoutCert verifies a timeout certificate.
	VerifyTimeoutCert(tc hs.TimeoutCert) bool
	// VerifyAggregateQC verifies an AggregateQC.
	VerifyAggregateQC(aggQC hs.AggregateQC) (highQC hs.QuorumCert, ok bool)
	Init(chain hs.BlockChain, configuration hs.Configuration)
}
