package block

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/holiman/uint256"
	"github.com/streamingfast/eth-go"
	"github.com/streamingfast/eth-go/rpc"
	pbeth "github.com/streamingfast/firehose-ethereum/types/pb/sf/ethereum/type/v2"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// chainKind identifies chain-specific RPC conventions that share transaction type bytes
// (e.g. 0x7e is an OP deposit or a Morph L1 message, 0x7f is Polygon state sync or MorphTx).
type chainKind int

const (
	chainKindGeneric chainKind = iota
	chainKindMorph
)

func detectChainKind(in *rpc.Block) chainKind {
	if in.NextL1MsgIndex != nil {
		return chainKindMorph
	}
	return chainKindGeneric
}

func RpcToEthBlock(in *rpc.Block, receipts map[string]*rpc.TransactionReceipt, logs map[string][]eth.Log, logger *zap.Logger) (*pbeth.Block, map[string]bool) {
	kind := detectChainKind(in)
	trx, hashesWithoutTo := toFirehoseTraces(in.Transactions, receipts, logs, kind, logger)

	var blobGasUsed *uint64
	if in.BlobGasUsed != nil {
		asUint := uint64(*in.BlobGasUsed)
		blobGasUsed = &asUint
	}

	var excessBlobGas *uint64
	if in.ExcessBlobGas != nil {
		asUint := uint64(*in.ExcessBlobGas)
		excessBlobGas = &asUint
	}

	var parentBeaconRoot []byte
	if in.ParentBeaconBlockRoot != nil {
		parentBeaconRoot = (*in.ParentBeaconBlockRoot).Bytes()
	}

	var requestsHash []byte
	if in.RequestsHash != nil {
		requestsHash = (*in.RequestsHash).Bytes()
	}

	var withdrawalHash []byte
	if in.WithdrawalsHash != nil {
		withdrawalHash = in.WithdrawalsHash.Bytes()
	}

	var slotNumber *uint64
	if in.SlotNumber != nil {
		asUint := uint64(*in.SlotNumber)
		slotNumber = &asUint
	}

	var blockAccessListHash []byte
	if in.BlockAccessListHash != nil {
		blockAccessListHash = (*in.BlockAccessListHash).Bytes()
	}

	var morphNextL1MsgIndex *uint64
	if in.NextL1MsgIndex != nil {
		asUint := uint64(*in.NextL1MsgIndex)
		morphNextL1MsgIndex = &asUint
	}

	totalDiff := BigIntFromEthUint256(in.TotalDifficulty)
	if totalDiff.String() == "" {
		totalDiff = nil
	}
	out := &pbeth.Block{
		DetailLevel:       pbeth.Block_DETAILLEVEL_BASE,
		Hash:              in.Hash.Bytes(),
		Number:            uint64(in.Number),
		Ver:               3,
		Size:              uint64(in.BlockSize),
		Uncles:            toFirehoseUncles(in.Uncles),
		TransactionTraces: trx,
		BalanceChanges:    nil, // not available
		CodeChanges:       nil, // not available
		Withdrawals:       ToFirehoseWithdrawals(in.Withdrawals),
		Header: &pbeth.BlockHeader{
			ParentHash:          in.ParentHash.Bytes(),
			Coinbase:            in.Miner,
			UncleHash:           in.UnclesSHA3,
			StateRoot:           in.StateRoot.Bytes(),
			TransactionsRoot:    in.TransactionsRoot.Bytes(),
			ReceiptRoot:         in.ReceiptsRoot.Bytes(),
			LogsBloom:           in.LogsBloom.Bytes(),
			Difficulty:          BigIntFromEthUint256(in.Difficulty),
			TotalDifficulty:     totalDiff,
			Number:              uint64(in.Number),
			GasLimit:            uint64(in.GasLimit),
			GasUsed:             uint64(in.GasUsed),
			Timestamp:           timestamppb.New(time.Time(in.Timestamp)),
			ExtraData:           in.ExtraData.Bytes(),
			Nonce:               uint64(in.Nonce),
			Hash:                in.Hash.Bytes(),
			MixHash:             in.MixHash.Bytes(),
			BaseFeePerGas:       BigIntFromEthUint256(in.BaseFeePerGas),
			WithdrawalsRoot:     withdrawalHash,
			BlobGasUsed:         blobGasUsed,
			ExcessBlobGas:       excessBlobGas,
			ParentBeaconRoot:    parentBeaconRoot,
			RequestsHash:        requestsHash,
			SlotNumber:          slotNumber,
			BlockAccessListHash: blockAccessListHash,
			TxDependency:        nil, // not available
			MorphNextL1MsgIndex: morphNextL1MsgIndex,
		},
	}
	return out, hashesWithoutTo
}

// ToFirehoseWithdrawals converts the RPC block withdrawals (EIP-4895) to their protobuf
// equivalent. Returns nil when in is nil, matching the Firehose block field for blocks
// without withdrawals (pre-Shanghai).
func ToFirehoseWithdrawals(in []rpc.Withdrawal) []*pbeth.Withdrawal {
	if in == nil {
		return nil
	}
	out := make([]*pbeth.Withdrawal, len(in))
	for i := range in {
		out[i] = &pbeth.Withdrawal{
			Index:          uint64(in[i].Index),
			ValidatorIndex: uint64(in[i].Validator),
			Address:        in[i].Address.Bytes(),
			Amount:         uint64(in[i].Amount),
		}
	}
	return out
}

func toFirehoseUncles(in []eth.Hash) []*pbeth.BlockHeader {
	out := make([]*pbeth.BlockHeader, len(in))
	for i := range in {
		out[i] = &pbeth.BlockHeader{
			Hash: in[i].Bytes(),
		}
	}
	return out
}

func toAccessList(in rpc.AccessList) []*pbeth.AccessTuple {
	out := make([]*pbeth.AccessTuple, len(in))
	for i, v := range in {
		out[i] = &pbeth.AccessTuple{
			Address: v.Address,
		}
		if v.StorageKeys != nil {
			out[i].StorageKeys = make([][]byte, len(v.StorageKeys))
			for ii, vv := range v.StorageKeys {
				out[i].StorageKeys[ii] = []byte(vv)
			}
		}
	}

	return out
}

// toSetCodeAuthorizations converts the raw EIP-7702 authorization tuples returned by the RPC.
// The RPC only exposes the signed tuple, 'discarded' (whether the chain applied it) is a
// Firehose-only, execution-dependent flag and is left unset here. 'authority' is recovered
// from the signature via rpc.SetCodeAuthorization.Authority, nil when unrecoverable (e.g. an
// invalid, all-zero signature).
func toSetCodeAuthorizations(in rpc.AuthorizationList) []*pbeth.SetCodeAuthorization {
	out := make([]*pbeth.SetCodeAuthorization, len(in))
	for i, v := range in {
		out[i] = &pbeth.SetCodeAuthorization{
			ChainId: pbeth.NewBigInt(int64(v.ChainID)).Bytes,
			Address: v.Address.Bytes(),
			Nonce:   uint64(v.Nonce),
			V:       uint32(v.YParity),
			R:       BigIntFromEthUint256(v.R).Bytes,
			S:       BigIntFromEthUint256(v.S).Bytes,
		}
		if authority, err := v.Authority(); err == nil {
			out[i].Authority = authority.Bytes()
		}
	}
	return out
}

type counter struct {
	val uint64
}

func (c *counter) next() uint64 {
	prev := c.val
	c.val++
	return prev
}

func convertTrx(transaction *rpc.Transaction, toBytes []byte, ordinal *counter, receipt *rpc.TransactionReceipt, logs []eth.Log, kind chainKind) *pbeth.TransactionTrace {
	var out *pbeth.TransactionTrace

	if kind == chainKindGeneric && (transaction.QueueIndex != nil || transaction.FeeTokenID != nil) {
		kind = chainKindMorph
	}

	out = &pbeth.TransactionTrace{
		Hash:         transaction.Hash.Bytes(),
		To:           toBytes,
		Nonce:        uint64(transaction.Nonce),
		GasLimit:     uint64(transaction.Gas),
		GasPrice:     BigIntFromEthUint256(transaction.GasPrice),
		Input:        transaction.Input.Bytes(),
		Value:        BigIntFromEthUint256(transaction.Value),
		From:         transaction.From.Bytes(),
		Index:        uint32(transaction.TransactionIndex),
		V:            pbeth.NewBigInt(int64(transaction.V)).Bytes,
		R:            BigIntFromEthUint256(transaction.R).Bytes,
		S:            BigIntFromEthUint256(transaction.S).Bytes,
		AccessList:   toAccessList(transaction.AccessList),
		BeginOrdinal: ordinal.next(), // 0 on first trx

		// MaxFeePerGas:            // not available on RPC
		// MaxPriorityFeePerGas:    // not available on RPC
		// ReturnData:              // not available on RPC
		// PublicKey:               // not available on RPC
		// Calls:                   // not available on RPC
	}

	if transaction.MaxFeePerBlobGas != nil {
		out.BlobGasFeeCap = BigIntFromEthUint256(transaction.MaxFeePerBlobGas)
	}
	if transaction.BlobVersionedHashes != nil {
		out.BlobHashes = HashesToBytes(transaction.BlobVersionedHashes)
	}
	if transaction.AuthorizationList != nil {
		out.SetCodeAuthorizations = toSetCodeAuthorizations(transaction.AuthorizationList)
	}

	rawType := uint64(transaction.Type)
	if receipt != nil {
		rawType = uint64(receipt.Type)
	}
	txType := resolveFirehoseTxType(rawType, kind)

	if txType == pbeth.TransactionTrace_TRX_TYPE_MORPH {
		out.MorphTrxInput = toMorphTrxInput(transaction)
	} else if txType == pbeth.TransactionTrace_TRX_TYPE_MORPH_L1_MESSAGE && transaction.QueueIndex != nil {
		out.MorphL1MessageTrxInput = &pbeth.MorphL1MessageTrxInput{
			QueueIndex: uint64(*transaction.QueueIndex),
		}
	}

	var fhReceipt *pbeth.TransactionReceipt
	fhReceipt = toFirehoseReceipts(receipt, ordinal, logs, kind, txType) // each log will increment the ordinal by 1
	out.Receipt = fhReceipt

	if receipt != nil {
		if receipt.Status != nil {
			out.Status = toFirehoseReceiptStatus(uint64(*receipt.Status))
		}
		out.BlobGas = receiptBlobGasUsed(receipt)
		out.Type = txType

		out.GasUsed = uint64(receipt.GasUsed)
	}
	out.EndOrdinal = ordinal.next()

	return out
}

func resolveFirehoseTxType(rawType uint64, kind chainKind) pbeth.TransactionTrace_Type {
	if kind == chainKindMorph {
		switch rawType {
		case 0x7e:
			return pbeth.TransactionTrace_TRX_TYPE_MORPH_L1_MESSAGE
		case 0x7f:
			return pbeth.TransactionTrace_TRX_TYPE_MORPH
		}
	}
	out := pbeth.TransactionTrace_Type(rawType)
	// Polygon 127 (0x7f) is state sync
	if out == 127 {
		return pbeth.TransactionTrace_TRX_TYPE_POLYGON_STATE_SYNC
	}
	return out
}

func toMorphTrxInput(transaction *rpc.Transaction) *pbeth.MorphTrxInput {
	var version uint32
	if transaction.Version != nil {
		version = uint32(*transaction.Version)
	}
	var feeTokenID uint32
	if transaction.FeeTokenID != nil {
		feeTokenID = uint32(*transaction.FeeTokenID)
	}
	var reference []byte
	if transaction.Reference != nil {
		reference = (*transaction.Reference).Bytes()
	}
	var memo []byte
	if len(transaction.Memo) > 0 {
		memo = transaction.Memo.Bytes()
	}
	return &pbeth.MorphTrxInput{
		Version:    version,
		FeeTokenId: feeTokenID,
		FeeLimit:   nonZeroBigIntFromEthUint256(transaction.FeeLimit),
		Reference:  reference,
		Memo:       memo,
	}
}

func toFirehoseReceiptStatus(in uint64) pbeth.TransactionTraceStatus {
	switch in {
	case 0:
		return pbeth.TransactionTraceStatus_FAILED
	case 1:
		return pbeth.TransactionTraceStatus_SUCCEEDED
	default:
		panic(fmt.Errorf("invalid receipt status: %d", in))
	}
}

func toFirehoseTraces(in *rpc.BlockTransactions, receipts map[string]*rpc.TransactionReceipt, logs map[string][]eth.Log, kind chainKind, logger *zap.Logger) (traces []*pbeth.TransactionTrace, hashesWithoutTo map[string]bool) {
	ordinal := &counter{}

	transactions, _ := in.Receipts() //todo: this is confusing, Why is it not called Transactions?
	out := make([]*pbeth.TransactionTrace, len(transactions))
	hashesWithoutTo = make(map[string]bool)
	loggedUnknownReceiptStatus := false
	for i := range transactions {
		txHash := eth.Hash(transactions[i].Hash.Bytes()).String()
		var toBytes []byte
		if transactions[i].To != nil {
			toBytes = transactions[i].To.Bytes()
		} else {
			hashesWithoutTo[txHash] = true
		}

		receipt := receipts[transactions[i].Hash.Pretty()]
		pbTrace := convertTrx(&transactions[i], toBytes, ordinal, receipt, logs[txHash], kind)
		if !loggedUnknownReceiptStatus && pbTrace.Status == pbeth.TransactionTraceStatus_UNKNOWN {
			logger.Warn("receipt status is nil, firehose transaction status will be 'Unknown' (if this is pre-byzantium, you should try using an Erigon endpoint to get the status)", zap.String("tx_hash", hex.EncodeToString(pbTrace.Hash)))
			loggedUnknownReceiptStatus = true
		}

		out[i] = pbTrace
	}
	return out, hashesWithoutTo
}

func toFirehoseReceipts(receipt *rpc.TransactionReceipt, ordinal *counter, logs []eth.Log, kind chainKind, txType pbeth.TransactionTrace_Type) *pbeth.TransactionReceipt {
	if receipt == nil {
		return &pbeth.TransactionReceipt{
			Logs: ethLogtoFirehoseLogs(logs, ordinal),
		}
	}

	var logBloom []byte
	if receipt.LogsBloom != nil {
		logBloom = receipt.LogsBloom.Bytes()
	}

	out := &pbeth.TransactionReceipt{
		StateRoot:         receipt.Root,
		CumulativeGasUsed: uint64(receipt.CumulativeGasUsed),
		LogsBloom:         logBloom,
		Logs:              toFirehoseLogs(receipt.Logs, ordinal),
	}

	out.BlobGasUsed = receiptBlobGasUsed(receipt)
	if receipt.BlobGasPrice != nil {
		out.BlobGasPrice = BigIntFromEthUint256(receipt.BlobGasPrice)
	}
	if kind == chainKindMorph && txType != pbeth.TransactionTrace_TRX_TYPE_MORPH_L1_MESSAGE {
		out.MorphTrxOutput = toMorphTrxOutput(receipt)
	}

	return out
}

func toMorphTrxOutput(receipt *rpc.TransactionReceipt) *pbeth.MorphTrxOutput {
	l1Fee := nonZeroBigIntFromEthUint256(receipt.L1Fee)
	feeRate := nonZeroBigIntFromEthUint256(receipt.FeeRate)
	tokenScale := nonZeroBigIntFromEthUint256(receipt.TokenScale)
	if l1Fee == nil && feeRate == nil && tokenScale == nil {
		return nil
	}
	return &pbeth.MorphTrxOutput{
		L1Fee:      l1Fee,
		FeeRate:    feeRate,
		TokenScale: tokenScale,
	}
}

// receiptBlobGasUsed returns the receipt's 'blobGasUsed' for blob transactions (type 3) and
// nil for every other type. OP-stack receipts since Jovian report the transaction's
// data-availability footprint as 'blobGasUsed' on all transactions, which is not blob gas.
func receiptBlobGasUsed(receipt *rpc.TransactionReceipt) *uint64 {
	if receipt.BlobGasUsed == nil || pbeth.TransactionTrace_Type(receipt.Type) != pbeth.TransactionTrace_TRX_TYPE_BLOB {
		return nil
	}
	blobGasUsed := uint64(*receipt.BlobGasUsed)
	return &blobGasUsed
}

func ethLogtoFirehoseLogs(logs []eth.Log, ordinal *counter) []*pbeth.Log {
	out := make([]*pbeth.Log, len(logs))
	for i, log := range logs {
		out[i] = &pbeth.Log{
			Address:    log.Address,
			Topics:     log.Topics,
			Data:       log.Data,
			BlockIndex: log.BlockIndex,
			Ordinal:    ordinal.next(),
			Index:      log.Index,
		}
	}
	return out
}

func toFirehoseLogs(logs []*rpc.LogEntry, ordinal *counter) []*pbeth.Log {
	out := make([]*pbeth.Log, len(logs))
	for i, log := range logs {
		out[i] = &pbeth.Log{
			Address:    log.Address.Bytes(),
			Topics:     HashesToBytes(logs[i].Topics),
			Data:       log.Data.Bytes(),
			BlockIndex: log.ToLog().BlockIndex,
			Ordinal:    ordinal.next(),
			Index:      uint32(log.LogIndex),
		}
	}
	return out
}

func nonZeroBigIntFromEthUint256(in *eth.Uint256) *pbeth.BigInt {
	if in == nil {
		return nil
	}
	out := BigIntFromEthUint256(in)
	if len(out.Bytes) == 0 {
		return nil
	}
	return out
}

func BigIntFromEthUint256(in *eth.Uint256) *pbeth.BigInt {
	if in == nil {
		return &pbeth.BigInt{}
	}

	in32 := (*uint256.Int)(in).Bytes32()
	slice := bytes.TrimLeft(in32[:], string([]byte{0}))
	if len(slice) == 0 {
		return &pbeth.BigInt{}
	}
	return pbeth.BigIntFromBytes(slice)
}

func BigIntFromEthUint256Padded32(in *eth.Uint256) *pbeth.BigInt {
	if in == nil {
		return &pbeth.BigInt{}
	}

	in32 := (*uint256.Int)(in).Bytes32()

	if in32 == [32]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0} {
		return &pbeth.BigInt{}
	}
	return pbeth.BigIntFromBytes(in32[:])
}

func HashesToBytes(in []eth.Hash) [][]byte {
	out := make([][]byte, len(in))
	for i := range in {
		out[i] = in[i].Bytes()
	}
	return out
}
