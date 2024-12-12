package hotstuff

import "math/big"

type SerdeQuorumSignature map[ID]SerdeSignature

type SerdeSignature struct {
	R, S   *big.Int
	Signer ID
}
type SerdeQuorumCert struct {
	Signature SerdeQuorumSignature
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
	Sig  SerdeQuorumSignature
	View View
}

type SerdeProposeMsg struct {
	ID          ID
	Block       SerdeBlock
	AggregateQC *SerdeAggregateQC
}
