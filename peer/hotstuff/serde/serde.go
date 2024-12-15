package serde

import (
	hs "go.dedis.ch/cs438/peer/hotstuff"
	"go.dedis.ch/cs438/peer/hotstuff/crypto/ecdsa"
	"golang.org/x/xerrors"
)

////////////////// Serialize ////////////////////

func SerializeProposeMsg(msg hs.ProposeMsg) (hs.SerdeProposeMsg, error) {

	serdeBlock, err := SerializeBlock(msg.Block)
	if err != nil {
		return hs.SerdeProposeMsg{}, err
	}

	aqc, err := SerializeAQC(msg.AggregateQC)
	if err != nil {
		return hs.SerdeProposeMsg{}, err
	}

	return hs.SerdeProposeMsg{ID: msg.ID, Block: serdeBlock, AggregateQC: aqc}, nil
}

func SerializeVoteMsg(msg hs.VoteMsg) (hs.SerdeVoteMsg, error) {
	pc, err := SerializePartialCert(msg.PartialCert)
	if err != nil {
		return hs.SerdeVoteMsg{}, xerrors.Errorf("error serializing VoteMsg: %v", err)
	}
	return hs.SerdeVoteMsg{
		ID:          msg.ID,
		PartialCert: pc,
		View:        msg.View,
	}, nil
}

func SerializeTimeoutMsg(msg hs.TimeoutMsg) (hs.SerdeTimeoutMsg, error) {
	viewQS, err := ecdsa.ToSerdeQuorumSignature(msg.ViewSignature)
	if err != nil {
		return hs.SerdeTimeoutMsg{}, xerrors.Errorf("error serializing QS: %v", err)
	}
	msgQS, err2 := ecdsa.ToSerdeQuorumSignature(msg.MsgSignature)
	if err2 != nil {
		return hs.SerdeTimeoutMsg{}, xerrors.Errorf("error serializing QS: %v", err)
	}
	syncInfo, err3 := SerializeSyncInfo(msg.SyncInfo)
	if err3 != nil {
		return hs.SerdeTimeoutMsg{}, xerrors.Errorf("error serializing SyncInfo: %v", err)
	}
	return hs.SerdeTimeoutMsg{
		ID:            msg.ID,
		View:          msg.View,
		ViewSignature: viewQS,
		MsgSignature:  msgQS,
		SyncInfo:      syncInfo,
	}, nil
}

func SerializeNewViewMsg(msg hs.NewViewMsg) (hs.SerdeNewViewMsg, error) {
	syncInfo, err := SerializeSyncInfo(msg.SyncInfo)
	if err != nil {
		return hs.SerdeNewViewMsg{}, xerrors.Errorf("error serializing syncInfo: %v", err)
	}
	return hs.SerdeNewViewMsg{ID: msg.ID, SyncInfo: syncInfo}, nil
}

func SerializeSyncInfo(si hs.SyncInfo) (hs.SerdeSyncInfo, error) {
	var serdeQC *hs.SerdeQuorumCert
	qc, qcPresent := si.QC()
	if qcPresent {
		var err error
		serdeQuorum, err := SerializeQuorumCert(qc)
		if err != nil {
			return hs.SerdeSyncInfo{}, xerrors.Errorf("error serializing QC: %v", err)
		}
		serdeQC = &serdeQuorum
	}
	var serdeTC *hs.SerdeTimeoutCert

	tc, tcPresent := si.TC()
	if tcPresent {
		var err error
		serdeTimeoutCert, err := SerializeTimeoutCert(tc)
		if err != nil {
			return hs.SerdeSyncInfo{}, xerrors.Errorf("error serializing TC: %v", err)
		}
		serdeTC = &serdeTimeoutCert
	}
	aqc, aqcPresent := si.AggQC()
	var serdeAQC *hs.SerdeAggregateQC
	if aqcPresent {
		var err error
		serdeAQC, err = SerializeAQC(&aqc)
		if err != nil {
			return hs.SerdeSyncInfo{}, xerrors.Errorf("error serializing AQC: %v", err)
		}
	}

	return hs.SerdeSyncInfo{Qc: serdeQC, Tc: serdeTC, Aqc: serdeAQC}, nil

}

func SerializePartialCert(pc hs.PartialCert) (hs.SerdePartialCert, error) {
	serdeQS, err := ecdsa.ToSerdeQuorumSignature(pc.Signature())
	if err != nil {
		return hs.SerdePartialCert{}, xerrors.Errorf("error serializing QS: %v", err)
	}
	return hs.SerdePartialCert{Signer: pc.Signer(), Signature: serdeQS, BlockHash: pc.BlockHash()}, nil
}

func SerializeTimeoutCert(tc hs.TimeoutCert) (hs.SerdeTimeoutCert, error) {
	serdeQS, err := ecdsa.ToSerdeQuorumSignature(tc.Signature())
	if err != nil {
		return hs.SerdeTimeoutCert{}, xerrors.Errorf("error serializing QS: %v", err)
	}
	return hs.SerdeTimeoutCert{
		Signature: serdeQS,
		View:      tc.View(),
	}, nil

}

func SerializeBlock(block *hs.Block) (*hs.SerdeBlock, error) {
	if block == nil {
		return nil, nil
	}
	serdeQC, err := SerializeQuorumCert(block.QuorumCert())
	if err != nil {
		return nil, xerrors.Errorf("error serializing qc %v", err)
	}
	return &hs.SerdeBlock{
		Hash:     block.Hash(),
		Parent:   block.Parent(),
		Proposer: block.Proposer(),
		Cmd:      block.Command(),
		Cert:     serdeQC,
		View:     block.View(),
	}, nil
}

func SerializeQuorumCert(qc hs.QuorumCert) (hs.SerdeQuorumCert, error) {
	serdeQS, err := ecdsa.ToSerdeQuorumSignature(qc.Signature())
	if err != nil {
		return hs.SerdeQuorumCert{}, xerrors.Errorf("error serializing qc: %v", err)
	}
	return hs.SerdeQuorumCert{
		Signature: serdeQS,
		View:      qc.View(),
		Hash:      qc.BlockHash(),
	}, nil
}

func SerializeAQC(aqc *hs.AggregateQC) (*hs.SerdeAggregateQC, error) {
	var res *hs.SerdeAggregateQC
	if aqc != nil {
		var err error
		serdeAQC := hs.SerdeAggregateQC{}
		serdeAQC.Qcs = make(map[hs.ID]hs.SerdeQuorumCert)
		serdeAQC.Sig, err = ecdsa.ToSerdeQuorumSignature(aqc.Sig())
		if err != nil {
			return nil, xerrors.Errorf("error serializing aqc: %v", err)
		}
		serdeAQC.View = aqc.View()
		for k, v := range aqc.QCs() {
			sig, err := ecdsa.ToSerdeQuorumSignature(v.Signature())
			if err != nil {
				return nil, xerrors.Errorf("error serializing aqc: %v", err)
			}
			serdeQC := hs.SerdeQuorumCert{
				Signature: sig,
				View:      v.View(),
				Hash:      v.BlockHash(),
			}
			serdeAQC.Qcs[k] = serdeQC
		}
		res = &serdeAQC
	}
	return res, nil
}

////////////////// Deserialize ////////////////////

func DeserializeProposeMsg(msg hs.SerdeProposeMsg) hs.ProposeMsg {
	block := DeserializeBlock(msg.Block)
	aqc := DeserializeAQC(msg.AggregateQC)
	return hs.ProposeMsg{
		ID:          msg.ID,
		Block:       block,
		AggregateQC: aqc,
	}
}

func DeserializeVoteMsg(msg hs.SerdeVoteMsg) hs.VoteMsg {
	pc := DeserializePartialCert(msg.PartialCert)
	return hs.VoteMsg{
		ID:          msg.ID,
		PartialCert: pc,
		View:        msg.View,
	}
}

func DeserializeTimeoutMsg(msg hs.SerdeTimeoutMsg) hs.TimeoutMsg {
	viewSig := ecdsa.FromSerdeQuorumSignature(msg.ViewSignature)
	msgSig := ecdsa.FromSerdeQuorumSignature(msg.MsgSignature)
	syncInfo := DeserializeSyncInfo(msg.SyncInfo)
	return hs.TimeoutMsg{
		ID:            msg.ID,
		View:          msg.View,
		ViewSignature: viewSig,
		MsgSignature:  msgSig,
		SyncInfo:      syncInfo,
	}
}

func DeserializeNewViewMsg(msg hs.SerdeNewViewMsg) hs.NewViewMsg {
	syncInfo := DeserializeSyncInfo(msg.SyncInfo)
	return hs.NewViewMsg{
		ID:       msg.ID,
		SyncInfo: syncInfo,
	}
}

func DeserializeSyncInfo(si hs.SerdeSyncInfo) hs.SyncInfo {
	syncInfo := hs.NewSyncInfo()
	if si.Tc != nil {
		tc := DeserializeTimeoutCert(*si.Tc)
		syncInfo = syncInfo.WithTC(tc)
	}
	if si.Qc != nil {
		qc := DeserializeQuorumCert(*si.Qc)
		syncInfo = syncInfo.WithQC(qc)
	}
	aqc := DeserializeAQC(si.Aqc)
	if aqc != nil {
		syncInfo = syncInfo.WithAggQC(*aqc)
	}
	return syncInfo
}

func DeserializeTimeoutCert(tc hs.SerdeTimeoutCert) hs.TimeoutCert {
	sig := ecdsa.FromSerdeQuorumSignature(tc.Signature)
	return hs.NewTimeoutCert(sig, tc.View)
}

func DeserializePartialCert(pc hs.SerdePartialCert) hs.PartialCert {
	qs := ecdsa.FromSerdeQuorumSignature(pc.Signature)
	return hs.NewPartialCert(qs, pc.BlockHash)
}

func DeserializeBlock(block *hs.SerdeBlock) *hs.Block {
	if block == nil {
		return nil
	}
	qc := DeserializeQuorumCert(block.Cert)
	return hs.NewBlock(block.Parent, qc, block.Cmd, block.View, block.Proposer)
}

func DeserializeQuorumCert(qc hs.SerdeQuorumCert) hs.QuorumCert {
	sig := ecdsa.FromSerdeQuorumSignature(qc.Signature)
	return hs.NewQuorumCert(sig, qc.View, qc.Hash)
}

func DeserializeAQC(aqc *hs.SerdeAggregateQC) *hs.AggregateQC {
	qcs := make(map[hs.ID]hs.QuorumCert)
	var res *hs.AggregateQC
	if aqc != nil {
		for k, v := range aqc.Qcs {
			deserSig := ecdsa.FromSerdeQuorumSignature(v.Signature)
			qc := hs.NewQuorumCert(deserSig, v.View, v.Hash)
			qcs[k] = qc
		}
		deserSig := ecdsa.FromSerdeQuorumSignature(aqc.Sig)
		tmp := hs.NewAggregateQC(qcs, deserSig, aqc.View)
		res = &tmp
	}
	return res
}
