// Package ecdsa implements the spec-k256 curve signature.
package ecdsa

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"

	"github.com/rs/zerolog"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
	"golang.org/x/xerrors"
)

const (
	// PrivateKeyFileType is the PEM type for a private key.
	PrivateKeyFileType = "ECDSA PRIVATE KEY"
	// PublicKeyFileType is the PEM type for a public key.
	PublicKeyFileType = "ECDSA PUBLIC KEY"
)

var (
	_ hs.QuorumSignature = (*crypto.Multi[*Signature])(nil)
	_ hs.IDSet           = (*crypto.Multi[*Signature])(nil)
	_ crypto.Signature   = (*Signature)(nil)
)

// Signature is an ECDSA signature.
type Signature struct {
	r, s   *big.Int
	signer hs.ID
}

// RestoreSignature restores an existing signature.
// It should not be used to create new signatures, use Sign instead.
func RestoreSignature(r, s *big.Int, signer hs.ID) *Signature {
	return &Signature{r, s, signer}
}

// Signer returns the ID of the replica that generated the signature.
func (sig Signature) Signer() hs.ID {
	return sig.signer
}

// R returns the r value of the signature.
func (sig Signature) R() *big.Int {
	return sig.r
}

// S returns the s value of the signature.
func (sig Signature) S() *big.Int {
	return sig.s
}

// ToBytes returns a raw byte string representation of the signature.
func (sig Signature) ToBytes() []byte {
	var b []byte
	b = append(b, sig.r.Bytes()...)
	b = append(b, sig.s.Bytes()...)
	return b
}

type ecdsaBase struct {
	configuration hs.Configuration
	logger        zerolog.Logger
}

// New returns a new instance of the BLS12 CryptoBase implementation.
func New(conf hs.Configuration, logger zerolog.Logger) modules.CryptoBase {
	return &ecdsaBase{
		configuration: conf,
		logger:        logger,
	}
}

func (ec *ecdsaBase) privateKey() *ecdsa.PrivateKey {
	return ec.configuration.PrivateKey.(*ecdsa.PrivateKey)
}

// Sign creates a cryptographic signature of the given message.
func (ec *ecdsaBase) Sign(message []byte) (signature hs.QuorumSignature, err error) {
	hash := sha256.Sum256(message)
	r, s, err := ecdsa.Sign(rand.Reader, ec.privateKey(), hash[:])
	if err != nil {
		return nil, fmt.Errorf("ecdsa: sign failed: %w", err)
	}
	return crypto.Multi[*Signature]{ec.configuration.ID: &Signature{
		r:      r,
		s:      s,
		signer: ec.configuration.ID,
	}}, nil
}

// Combine combines multiple signatures into a single signature.
func (ec *ecdsaBase) Combine(signatures ...hs.QuorumSignature) (hs.QuorumSignature, error) {
	if len(signatures) < 2 {
		return nil, crypto.ErrCombineMultiple
	}

	ts := make(crypto.Multi[*Signature])
	for _, sig1 := range signatures {
		if sig2, ok := sig1.(crypto.Multi[*Signature]); ok {
			for id, s := range sig2 {
				if _, duplicate := ts[id]; duplicate {
					return nil, crypto.ErrCombineOverlap
				}
				ts[id] = s
			}
		} else {
			ec.logger.Panic().Msgf("cannot combine signature of incompatible type %T (expected %T)", sig1, sig2)
		}
	}
	return ts, nil
}

// Verify verifies the given quorum signature against the message.
func (ec *ecdsaBase) Verify(signature hs.QuorumSignature, message []byte) bool {
	s, ok := signature.(crypto.Multi[*Signature])
	if !ok {
		ec.logger.Panic().Msgf("cannot verify signature of incompatible type %T (expected %T)", signature, s)
	}
	n := signature.Participants().Len()
	if n == 0 {
		return false
	}

	results := make(chan bool, n)
	hash := sha256.Sum256(message)
	for _, sig := range s {
		go func(sig *Signature, hash hs.Hash) {
			results <- ec.verifySingle(sig, hash)
		}(sig, hash)
	}
	valid := true
	for range s {
		if !<-results {
			valid = false
		}
	}
	return valid
}

// BatchVerify verifies the given quorum signature against the batch of messages.
func (ec *ecdsaBase) BatchVerify(signature hs.QuorumSignature, batch map[hs.ID][]byte) bool {
	s, ok := signature.(crypto.Multi[*Signature])
	if !ok {
		ec.logger.Panic().Msgf("cannot verify signature of incompatible type %T (expected %T)", signature, s)
	}
	n := signature.Participants().Len()
	if n == 0 {
		return false
	}

	results := make(chan bool, n)
	set := make(map[hs.Hash]struct{})
	for id, sig := range s {
		message, ok := batch[id]
		if !ok {
			return false
		}
		hash := sha256.Sum256(message)
		set[hash] = struct{}{}
		go func(sig *Signature, hash hs.Hash) {
			results <- ec.verifySingle(sig, hash)
		}(sig, hash)
	}
	valid := true
	for range s {
		if !<-results {
			valid = false
		}
	}

	// valid if all partial signatures are valid and there are no duplicate messages
	return valid && len(set) == len(batch)
}

func (ec *ecdsaBase) verifySingle(sig *Signature, hash hs.Hash) bool {
	replica, ok := ec.configuration.Replicas[sig.Signer()]
	if !ok {
		ec.logger.Warn().Msgf("ecdsaBase: got signature from replica whose ID (%d) was not in the config.", sig.Signer())
		return false
	}
	pk := replica.PublicKey.(*ecdsa.PublicKey)
	return ecdsa.Verify(pk, hash[:], sig.R(), sig.S())
}

func ToSerdeQuorumSignature(sig hs.QuorumSignature) (*hs.SerdeQuorumSignature, error) {
	if sig == nil {
		return nil, nil
	}
	ecdsaSig, ok := sig.(crypto.Multi[*Signature])
	if !ok {
		return nil, xerrors.Errorf("signature for hotstuff must be of type ECDSA.")
	}
	qc := &hs.SerdeQuorumSignature{}
	for k, v := range ecdsaSig {
		(*qc)[k] = hs.SerdeSignature{R: v.r, S: v.s, Signer: v.signer}
	}
	return qc, nil
}

func FromSerdeQuorumSignature(sig *hs.SerdeQuorumSignature) hs.QuorumSignature {
	if sig == nil {
		return nil
	}
	qc := crypto.Multi[*Signature]{}
	for k, v := range *sig {
		qc[k] = &Signature{r: v.R, s: v.S, signer: v.Signer}
	}
	return qc
}
