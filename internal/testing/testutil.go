// Package testutil provides helper methods that are useful for implementing tests.
package testing

import (
	"testing"

	"go.dedis.ch/cs438/peer"
	"go.dedis.ch/cs438/peer/impl/crypto/bls12"
	"go.dedis.ch/cs438/peer/impl/crypto/keygen"
	"go.dedis.ch/cs438/peer/impl/modules"
	"go.dedis.ch/cs438/types"
)

// Sign creates a signature using the given signer.
func Sign(t *testing.T, message []byte, signer modules.Crypto) types.QuorumSignature {
	t.Helper()
	sig, err := signer.Sign(message)
	if err != nil {
		t.Fatalf("Failed to sign block: %v", err)
	}
	return sig
}

// CreateSignatures creates partial certificates from multiple signers.
func CreateSignatures(t *testing.T, message []byte, signers []modules.Crypto) []types.QuorumSignature {
	t.Helper()
	sigs := make([]types.QuorumSignature, 0, len(signers))
	for _, signer := range signers {
		sigs = append(sigs, Sign(t, message, signer))
	}
	return sigs
}

func signer(s types.QuorumSignature) types.ID {
	var signer types.ID
	s.Participants().RangeWhile(func(i types.ID) bool {
		signer = i
		return false
	})
	return signer
}

// CreateTimeouts creates a set of TimeoutMsg messages from the given signers.
func CreateTimeouts(t *testing.T, view types.View, signers []modules.Crypto) (timeouts []types.HSTimeoutMsg) {
	t.Helper()
	timeouts = make([]types.HSTimeoutMsg, 0, len(signers))
	viewSigs := CreateSignatures(t, view.ToBytes(), signers)
	for _, sig := range viewSigs {
		timeouts = append(timeouts, types.HSTimeoutMsg{
			ID:            signer(sig),
			View:          view,
			ViewSignature: sig,
			SyncInfo:      types.NewSyncInfo().WithQC(types.NewQuorumCert(nil, 0, peer.GetGenesis().Hash())),
		})
	}
	for i := range timeouts {
		timeouts[i].MsgSignature = Sign(t, timeouts[i].ToBytes(), signers[i])
	}
	return timeouts
}

// CreatePC creates a partial certificate using the given signer.
func CreatePC(t *testing.T, block *types.Block, signer modules.Crypto) types.PartialCert {
	t.Helper()
	pc, err := signer.CreatePartialCert(block)
	if err != nil {
		t.Fatalf("Failed to create partial certificate: %v", err)
	}
	return pc
}

// CreatePCs creates one partial certificate using each of the given signers.
func CreatePCs(t *testing.T, block *types.Block, signers []modules.Crypto) []types.PartialCert {
	t.Helper()
	pcs := make([]types.PartialCert, 0, len(signers))
	for _, signer := range signers {
		pcs = append(pcs, CreatePC(t, block, signer))
	}
	return pcs
}

// CreateQC creates a QC using the given signers.
func CreateQC(t *testing.T, block *types.Block, signers []modules.Crypto) types.QuorumCert {
	t.Helper()
	if len(signers) == 0 {
		return types.QuorumCert{}
	}
	qc, err := signers[0].CreateQuorumCert(block, CreatePCs(t, block, signers))
	if err != nil {
		t.Fatalf("Failed to create QC: %v", err)
	}
	return qc
}

// CreateTC generates a TC using the given signers.
func CreateTC(t *testing.T, view types.View, signers []modules.Crypto) types.TimeoutCert {
	t.Helper()
	if len(signers) == 0 {
		return types.TimeoutCert{}
	}
	tc, err := signers[0].CreateTimeoutCert(view, CreateTimeouts(t, view, signers))
	if err != nil {
		t.Fatalf("Failed to create TC: %v", err)
	}
	return tc
}

// GenerateECDSAKey generates an ECDSA private key for use in tests.
func GenerateECDSAKey(t *testing.T) types.PrivateKey {
	t.Helper()
	key, err := keygen.GenerateECDSAPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateEDDSAKey generates an ECDSA private key for use in tests.
func GenerateEDDSAKey(t *testing.T) types.PrivateKey {
	t.Helper()
	_, key, err := keygen.GenerateED25519Key()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateBLS12Key generates a BLS12-381 private key for use in tests.
func GenerateBLS12Key(t *testing.T) types.PrivateKey {
	t.Helper()
	key, err := bls12.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	return key
}

// GenerateKeys generates n keys.
func GenerateKeys(t *testing.T, n int, keyFunc func(t *testing.T) types.PrivateKey) (keys []types.PrivateKey) {
	keys = make([]types.PrivateKey, n)
	for i := 0; i < n; i++ {
		keys[i] = keyFunc(t)
	}
	return keys
}

// NewProposeMsg wraps a new block in a ProposeMsg.
func NewProposeMsg(parent types.Hash, qc types.QuorumCert, cmd types.Command, view types.View, id types.ID) types.HSProposeMsg {
	return types.HSProposeMsg{ID: id, Block: types.NewBlock(parent, qc, cmd, view, id)}
}

type leaderRotation struct {
	t     *testing.T
	order []types.ID
}

// GetLeader returns the id of the leader in the given view.
func (l leaderRotation) GetLeader(v types.View) types.ID {
	l.t.Helper()
	if v == 0 {
		l.t.Fatalf("attempt to get leader for view 0")
	}
	if v > types.View(len(l.order)) {
		l.t.Fatalf("leader rotation only defined up to view: %v", len(l.order))
	}
	return l.order[v-1]
}

// NewLeaderRotation returns a leader rotation implementation that will return leaders in the specified order.
func NewLeaderRotation(t *testing.T, order ...types.ID) modules.LeaderRotation {
	t.Helper()
	return leaderRotation{t, order}
}
