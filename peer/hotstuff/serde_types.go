package hotstuff

import "math/big"

type SerdeProposeMsg struct {
	ID          ID
	Block       *SerdeBlock
	AggregateQC *SerdeAggregateQC
}

type SerdeVoteMsg struct {
	ID          ID
	PartialCert SerdePartialCert
	Deferred    bool
}

type SerdeTimeoutMsg struct {
	ID            ID
	View          View
	ViewSignature *SerdeQuorumSignature
	MsgSignature  *SerdeQuorumSignature
	SyncInfo      SerdeSyncInfo
}

type SerdeNewViewMsg struct {
	ID       ID
	SyncInfo SerdeSyncInfo
}

type SerdeQuorumSignature map[ID]SerdeSignature

type SerdeSignature struct {
	R, S   *big.Int
	Signer ID
}
type SerdeQuorumCert struct {
	Signature *SerdeQuorumSignature
	View      View
	Hash      Hash
}

type SerdeBlock struct {
	Hash     Hash
	Parent   Hash
	Proposer ID
	Cmd      Command
	Cert     SerdeQuorumCert
	View     View
}

type SerdeAggregateQC struct {
	Qcs  map[ID]SerdeQuorumCert
	Sig  *SerdeQuorumSignature
	View View
}

type SerdePartialCert struct {
	Signer    ID
	Signature *SerdeQuorumSignature
	BlockHash Hash
}

type SerdeSyncInfo struct {
	Qc  *SerdeQuorumCert
	Tc  *SerdeTimeoutCert
	Aqc *SerdeAggregateQC
}

type SerdeTimeoutCert struct {
	Signature *SerdeQuorumSignature
	View      View
}

