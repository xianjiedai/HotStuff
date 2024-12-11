package serde

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto/ecdsa"
	"golang.org/x/xerrors"
)

////////////////// Serializable Messages ////////////////////

func SerializeProposeMsg(msg hs.ProposeMsg) (hs.SerdeProposeMsg, error) {
	serdeQS, err := ecdsa.ToSerdeQuorumSignature(msg.Block.QuorumCert().Signature())
	if err != nil {
		return hs.SerdeProposeMsg{}, xerrors.Errorf("could not serialize quorum signature: %v", err)
	}
	serdeQC := hs.SerdeQuorumCert{
		Signature: serdeQS,
		View:      msg.Block.QuorumCert().View(),
		Hash:      msg.Block.QuorumCert().BlockHash(),
	}
	serdeBlock := hs.SerdeBlock{
		Hash:     msg.Block.Hash(),
		Parent:   msg.Block.Parent(),
		Proposer: msg.Block.Proposer(),
		Cmd:      msg.Block.Command(),
		Cert:     serdeQC,
		View:     msg.Block.View(),
	}

	serdeAQC := hs.SerdeAggregateQC{}
	if msg.AggregateQC != nil {
		serdeAQC.Qcs = make(map[hs.ID]hs.SerdeQuorumCert)
		serdeAQC.Sig, err = ecdsa.ToSerdeQuorumSignature(msg.AggregateQC.Sig())
		if err != nil {
			return hs.SerdeProposeMsg{}, xerrors.Errorf("could not serialize quorum signature: %v", err)
		}
		serdeAQC.View = msg.AggregateQC.View()
		for k, v := range msg.AggregateQC.QCs() {
			sig, err := ecdsa.ToSerdeQuorumSignature(v.Signature())
			if err != nil {
				return hs.SerdeProposeMsg{}, xerrors.Errorf("could not serialize quorum signature: %v", err)
			}
			serdeQC := hs.SerdeQuorumCert{
				Signature: sig,
				View:      v.View(),
				Hash:      v.BlockHash(),
			}
			serdeAQC.Qcs[k] = serdeQC
		}
	}
	return hs.SerdeProposeMsg{ID: msg.ID, Block: serdeBlock, AggregateQC: &serdeAQC}, nil
}

func DeserializeProposeMsg(msg hs.SerdeProposeMsg) (hs.ProposeMsg, error) {
	sig := ecdsa.FromSerdeQuorumSignature(msg.Block.Cert.Signature)
	qc := hs.NewQuorumCert(sig, msg.Block.Cert.View, msg.Block.Cert.Hash)
	block := hs.NewBlock(msg.Block.Parent, qc, msg.Block.Cmd, msg.Block.View, msg.Block.Proposer)
	qcs := make(map[hs.ID]hs.QuorumCert)
	var aqc *hs.AggregateQC
	if msg.AggregateQC != nil {
		for k, v := range msg.AggregateQC.Qcs {
			deserSig := ecdsa.FromSerdeQuorumSignature(v.Signature)
			qc := hs.NewQuorumCert(deserSig, v.View, v.Hash)
			qcs[k] = qc
		}
		deserSig := ecdsa.FromSerdeQuorumSignature(msg.AggregateQC.Sig)
		tmp := hs.NewAggregateQC(qcs, deserSig, msg.AggregateQC.View)
		aqc = &tmp
	}
	return hs.ProposeMsg{
		ID:          msg.ID,
		Block:       block,
		AggregateQC: aqc,
	}, nil
}
