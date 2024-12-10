// Package eddsa implements the ed25519 curve signature.
package eddsa

import (
	"crypto/ed25519"
	"crypto/sha256"

	"github.com/rs/zerolog"
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
)

const (
	// PrivateKeyFileType is the PEM type for a private key.
	PrivateKeyFileType = "EDDSA PRIVATE KEY"
	// PublicKeyFileType is the PEM type for a public key.
	PublicKeyFileType = "EDDSA PUBLIC KEY"
)

var (
	_ hs.QuorumSignature = (*crypto.Multi[*Signature])(nil)
	_ hs.IDSet           = (*crypto.Multi[*Signature])(nil)
	_ crypto.Signature   = (*Signature)(nil)
)

// Signature is an EDDSA signature.
type Signature struct {
	signer hs.ID
	sign   []byte
}

// RestoreSignature restores an existing signature.
// It should not be used to create new signatures, use Sign instead.
func RestoreSignature(sign []byte, signer hs.ID) *Signature {
	return &Signature{signer, sign}
}

// Signer returns the ID of the replica that generated the signature.
func (sig Signature) Signer() hs.ID {
	return sig.signer
}

// ToBytes returns a raw byte string representation of the signature.
func (sig Signature) ToBytes() []byte {
	var b []byte
	b = append(b, sig.sign...)
	return b
}

type eddsaBase struct {
	configuration hs.Configuration
	logger        zerolog.Logger
}

// New returns a new instance of the EDDSA CryptoBase implementation.
func New(conf hs.Configuration, logger zerolog.Logger) modules.CryptoBase {
	return &eddsaBase{
		configuration: conf,
		logger:        logger,
	}
}

func (ed *eddsaBase) privateKey() ed25519.PrivateKey {
	return ed.configuration.PrivateKey.(ed25519.PrivateKey)
}

// Sign creates a cryptographic signature of the given message.
func (ed *eddsaBase) Sign(message []byte) (signature hs.QuorumSignature, err error) {
	sign := ed25519.Sign(ed.privateKey(), message)
	eddsaSign := &Signature{signer: ed.configuration.ID, sign: sign}
	return crypto.Multi[*Signature]{ed.configuration.ID: eddsaSign}, nil
}

// Combine combines multiple signatures into a single signature.
func (ed *eddsaBase) Combine(signatures ...hs.QuorumSignature) (hs.QuorumSignature, error) {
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
			ed.logger.Panic().Msgf("cannot combine signature of incompatible type %T (expected %T)", sig1, sig2)
		}
	}
	return ts, nil
}

// Verify verifies the given quorum signature against the message.
func (ed *eddsaBase) Verify(signature hs.QuorumSignature, message []byte) bool {
	s, ok := signature.(crypto.Multi[*Signature])
	if !ok {
		ed.logger.Panic().Msgf("cannot verify signature of incompatible type %T (expected %T)", signature, s)
	}
	n := signature.Participants().Len()
	if n == 0 {
		return false
	}

	results := make(chan bool, n)
	for _, sig := range s {
		go func(sig *Signature, msg []byte) {
			results <- ed.verifySingle(sig, msg)
		}(sig, message)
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
func (ed *eddsaBase) BatchVerify(signature hs.QuorumSignature, batch map[hs.ID][]byte) bool {
	s, ok := signature.(crypto.Multi[*Signature])
	if !ok {
		ed.logger.Panic().Msgf("cannot verify signature of incompatible type %T (expected %T)", signature, s)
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
		go func(sig *Signature, msg []byte) {
			results <- ed.verifySingle(sig, msg)
		}(sig, message)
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

func (ed *eddsaBase) verifySingle(sig *Signature, message []byte) bool {
	replica, ok := ed.configuration.Replicas[sig.Signer()]
	if !ok {
		ed.logger.Warn().Msgf("eddsaBase: got signature from replica whose ID (%d) was not in the config.", sig.Signer())
		return false
	}
	pk := replica.PublicKey.(ed25519.PublicKey)
	return ed25519.Verify(pk, message, sig.sign)
}
