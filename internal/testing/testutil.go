// Package testutil provides helper methods that are useful for implementing tests.
package testing

import (
	"testing"

	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto/bls12"
	"go.dedis.ch/cs438/peer/hotstuff/crypto/keygen"
	"go.dedis.ch/cs438/peer/hotstuff/modules"
)

// Sign creates a signature using the given signer.
func Sign(t *testing.T, message []byte, signer modules.Crypto) hs.QuorumSignature {
	t.Helper()
	sig, err := signer.Sign(message)
	if err != nil {
		t.Fatalf("Failed to sign block: %v", err)
	}
	return sig
}

// CreateSignatures creates partial certificates from multiple signers.
func CreateSignatures(t *testing.T, message []byte, signers []modules.Crypto) []hs.QuorumSignature {
	t.Helper()
	sigs := make([]hs.QuorumSignature, 0, len(signers))
	for _, signer := range signers {
		sigs = append(sigs, Sign(t, message, signer))
	}
	return sigs
}

func signer(s hs.QuorumSignature) hs.ID {
	var signer hs.ID
	s.Participants().RangeWhile(func(i hs.ID) bool {
		signer = i
		return false
	})
	return signer
}

// CreateTimeouts creates a set of TimeoutMsg messages from the given signers.
func CreateTimeouts(t *testing.T, view hs.View, signers []modules.Crypto) (timeouts []hs.TimeoutMsg) {
	t.Helper()
	timeouts = make([]hs.TimeoutMsg, 0, len(signers))
	viewSigs := CreateSignatures(t, view.ToBytes(), signers)
	for _, sig := range viewSigs {
		timeouts = append(timeouts, hs.TimeoutMsg{
			ID:            signer(sig),
			View:          view,
			ViewSignature: sig,
			SyncInfo:      hs.NewSyncInfo().WithQC(hs.NewQuorumCert(nil, 0, hs.GetGenesis().Hash())),
		})
	}
	for i := range timeouts {
		timeouts[i].MsgSignature = Sign(t, timeouts[i].ToBytes(), signers[i])
	}
	return timeouts
}

// CreatePC creates a partial certificate using the given signer.
func CreatePC(t *testing.T, block *hs.Block, signer modules.Crypto) hs.PartialCert {
	t.Helper()
	pc, err := signer.CreatePartialCert(block)
	if err != nil {
		t.Fatalf("Failed to create partial certificate: %v", err)
	}
	return pc
}

// CreatePCs creates one partial certificate using each of the given signers.
func CreatePCs(t *testing.T, block *hs.Block, signers []modules.Crypto) []hs.PartialCert {
	t.Helper()
	pcs := make([]hs.PartialCert, 0, len(signers))
	for _, signer := range signers {
		pcs = append(pcs, CreatePC(t, block, signer))
	}
	return pcs
}

// CreateQC creates a QC using the given signers.
func CreateQC(t *testing.T, block *hs.Block, signers []modules.Crypto) hs.QuorumCert {
	t.Helper()
	if len(signers) == 0 {
		return hs.QuorumCert{}
	}
	qc, err := signers[0].CreateQuorumCert(block, CreatePCs(t, block, signers))
	if err != nil {
		t.Fatalf("Failed to create QC: %v", err)
	}
	return qc
}

// CreateTC generates a TC using the given signers.
func CreateTC(t *testing.T, view hs.View, signers []modules.Crypto) hs.TimeoutCert {
	t.Helper()
	if len(signers) == 0 {
		return hs.TimeoutCert{}
	}
	tc, err := signers[0].CreateTimeoutCert(view, CreateTimeouts(t, view, signers))
	if err != nil {
		t.Fatalf("Failed to create TC: %v", err)
	}
	return tc
}

// GenerateECDSAKey generates an ECDSA private key for use in tests.
func GenerateECDSAKey(t *testing.T) hs.PrivateKey {
	t.Helper()
	key, err := keygen.GenerateECDSAPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateEDDSAKey generates an ECDSA private key for use in tests.
func GenerateEDDSAKey(t *testing.T) hs.PrivateKey {
	t.Helper()
	_, key, err := keygen.GenerateED25519Key()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateBLS12Key generates a BLS12-381 private key for use in tests.
func GenerateBLS12Key(t *testing.T) hs.PrivateKey {
	t.Helper()
	key, err := bls12.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateKeys generates n keys.
func GenerateKeys(t *testing.T, n int, keyFunc func(t *testing.T) hs.PrivateKey) (keys []hs.PrivateKey) {
	keys = make([]hs.PrivateKey, n)
	for i := 0; i < n; i++ {
		keys[i] = keyFunc(t)
	}
	return keys
}

// NewProposeMsg wraps a new block in a ProposeMsg.
func NewProposeMsg(parent hs.Hash, qc hs.QuorumCert, cmd hs.Command, view hs.View, id hs.ID) hs.ProposeMsg {
	return hs.ProposeMsg{ID: id, Block: hs.NewBlock(parent, qc, cmd, view, id)}
}

type leaderRotation struct {
	t     *testing.T
	order []hs.ID
}

// GetLeader returns the id of the leader in the given view.
func (l leaderRotation) GetLeader(v hs.View) hs.ID {
	l.t.Helper()
	if v == 0 {
		l.t.Fatalf("attempt to get leader for view 0")
	}
	if v > hs.View(len(l.order)) {
		l.t.Fatalf("leader rotation only defined up to view: %v", len(l.order))
	}
	return l.order[v-1]
}

// NewLeaderRotation returns a leader rotation implementation that will return leaders in the specified order.
func NewLeaderRotation(t *testing.T, order ...hs.ID) modules.LeaderRotation {
	t.Helper()
	return leaderRotation{t, order}
}
