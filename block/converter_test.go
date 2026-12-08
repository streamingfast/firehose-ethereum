package block

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/streamingfast/eth-go"
	"github.com/streamingfast/eth-go/rpc"
	pbeth "github.com/streamingfast/firehose-ethereum/types/pb/sf/ethereum/type/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestConvertTrx(t *testing.T) {
	tests := []struct {
		beginOrdinal uint64
		logs         []*rpc.LogEntry
	}{
		{
			beginOrdinal: 0,
			logs:         nil,
		},
		{
			beginOrdinal: 0,
			logs: []*rpc.LogEntry{
				{},
				{},
				{},
			},
		},
		{
			beginOrdinal: 10,
			logs: []*rpc.LogEntry{
				{},
				{},
				{},
			},
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			in := &rpc.Transaction{}
			ordinal := &counter{
				val: test.beginOrdinal,
			}

			receipt := &rpc.TransactionReceipt{
				Logs: test.logs,
			}

			out := convertTrx(in, nil, ordinal, receipt, nil, chainKindGeneric)

			i := test.beginOrdinal
			assert.Equal(t, i, out.BeginOrdinal)
			i++

			for _, outlog := range out.Receipt.Logs {
				assert.Equal(t, outlog.Ordinal, i)
				i++
			}

			assert.Equal(t, i, out.EndOrdinal)
		})
	}

}

// TestToSetCodeAuthorizations checks that the RPC->pbeth wiring populates the recovered
// 'authority' (via rpc.SetCodeAuthorization.Authority, see eth-go) while leaving 'discarded'
// unset, since it is a Firehose-only, execution-dependent flag the RPC doesn't expose.
// The exact recovery math (RLP payload, magic byte, signature recovery byte offset) is eth-go's
// responsibility and is tested there against the same fixture data.
// TestToFirehoseWithdrawals checks the EIP-4895 conversion, including that a block without
// withdrawals (nil slice, e.g. pre-Shanghai) stays nil rather than becoming an empty slice,
// so it compares equal to a Firehose block that never had withdrawals (see compare-blocks-rpc).
func TestToFirehoseWithdrawals(t *testing.T) {
	assert.Nil(t, ToFirehoseWithdrawals(nil))

	out := ToFirehoseWithdrawals([]rpc.Withdrawal{})
	assert.NotNil(t, out)
	assert.Len(t, out, 0)

	address, err := eth.NewAddress("0x8d58f7e2e58471b46d20a66a61f4cde3c78ab6c0")
	require.NoError(t, err)

	out = ToFirehoseWithdrawals([]rpc.Withdrawal{
		{Index: 0, Validator: 96, Address: eth.Address(address), Amount: 429863},
	})
	require.Len(t, out, 1)
	assert.Equal(t, uint64(0), out[0].Index)
	assert.Equal(t, uint64(96), out[0].ValidatorIndex)
	assert.Equal(t, uint64(429863), out[0].Amount)
	assert.Equal(t, []byte(address), out[0].Address)
}

func TestToSetCodeAuthorizations(t *testing.T) {
	tests := []struct {
		name          string
		json          string
		wantAuthority string // empty means nil/unrecoverable
	}{
		{
			name:          "valid signature",
			json:          `{"chainId":"0x539","address":"0x48b92f7af3a76831e4f5da69959554ad2c134a90","nonce":"0x1","yParity":"0x0","r":"0x7d229398f62c67ab5341ee6b433f3828d23f4b5315b7c7c7f5ec93bd81c16b2a","s":"0xfb34e96be711b61f95f9a4e718b6a77a9dea9eb307dd303a194240ed49a02d5"}`,
			wantAuthority: "0x71562b71999873db5b286df957af199ec94617f7",
		},
		{
			name:          "invalid all-zero signature cannot be recovered",
			json:          `{"chainId":"0x0","address":"0xa1128904651b17348a17344b066b4a0ae69ae06f","nonce":"0x0","yParity":"0x1","r":"0x0","s":"0x0"}`,
			wantAuthority: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var auth rpc.SetCodeAuthorization
			require.NoError(t, json.Unmarshal([]byte(test.json), &auth))

			out := toSetCodeAuthorizations(rpc.AuthorizationList{auth})
			require.Len(t, out, 1)
			assert.False(t, out[0].Discarded)

			if test.wantAuthority == "" {
				assert.Nil(t, out[0].Authority)
				return
			}

			expected, err := eth.NewAddress(test.wantAuthority)
			require.NoError(t, err)
			assert.Equal(t, []byte(expected), out[0].Authority)
		})
	}
}

// TestConvertTrxBlobGas checks that blob gas is only taken from blob transaction (type 3)
// receipts. OP-stack receipts since Jovian carry 'blobGasUsed' on every transaction.
func TestConvertTrxBlobGas(t *testing.T) {
	tests := []struct {
		name            string
		receiptJSON     string
		wantBlobGasUsed *uint64
	}{
		{
			name:            "op-stack dynamic fee transaction with blobGasUsed",
			receiptJSON:     `{"type":"0x2","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","blobGasUsed":"0x1a0","logs":[]}`,
			wantBlobGasUsed: nil,
		},
		{
			name:            "blob transaction",
			receiptJSON:     `{"type":"0x3","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","blobGasUsed":"0x20000","blobGasPrice":"0x1","logs":[]}`,
			wantBlobGasUsed: new(uint64(0x20000)),
		},
		{
			name:            "blob transaction without blobGasUsed",
			receiptJSON:     `{"type":"0x3","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","logs":[]}`,
			wantBlobGasUsed: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			receipt := &rpc.TransactionReceipt{}
			require.NoError(t, json.Unmarshal([]byte(test.receiptJSON), receipt))

			out := convertTrx(&rpc.Transaction{}, nil, &counter{}, receipt, nil, chainKindGeneric)

			assert.Equal(t, test.wantBlobGasUsed, out.BlobGas)
			assert.Equal(t, test.wantBlobGasUsed, out.Receipt.BlobGasUsed)
		})
	}
}

func TestRpcToEthBlockMorphAndChainDisambiguation(t *testing.T) {
	// 1. Morph block: header nextL1MsgIndex, 0x7e L1 message, 0x7f MorphTx V1, and receipt MorphTrxOutput.
	var morphBlock rpc.Block
	require.NoError(t, json.Unmarshal([]byte(`{
		"number":"0x5",
		"hash":"0x1111111111111111111111111111111111111111111111111111111111111111",
		"parentHash":"0x2222222222222222222222222222222222222222222222222222222222222222",
		"timestamp":"0x60000000",
		"stateRoot":"0x3333333333333333333333333333333333333333333333333333333333333333",
		"transactionsRoot":"0x4444444444444444444444444444444444444444444444444444444444444444",
		"receiptsRoot":"0x5555555555555555555555555555555555555555555555555555555555555555",
		"mixHash":"0x0000000000000000000000000000000000000000000000000000000000000000",
		"gasLimit":"0x1c9c380",
		"gasUsed":"0xa410",
		"difficulty":"0x0",
		"totalDifficulty":"0x0",
		"miner":"0x0000000000000000000000000000000000000000",
		"logsBloom":"0x00",
		"extraData":"0x",
		"baseFeePerGas":"0xf4240",
		"nextL1MsgIndex":"0x3",
		"transactions":[
			{
				"hash":"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				"transactionIndex":"0x0",
				"type":"0x7e",
				"queueIndex":"0x2",
				"from":"0x000000000000000000000000000000000000dead",
				"to":"0x000000000000000000000000000000000000beef",
				"gas":"0x5208",
				"gasPrice":"0x0",
				"value":"0x0",
				"nonce":"0x0",
				"input":"0x"
			},
			{
				"hash":"0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
				"transactionIndex":"0x1",
				"type":"0x7f",
				"version":"0x1",
				"feeTokenID":"0x1",
				"feeLimit":"0x3e8",
				"reference":"0xabababababababababababababababababababababababababababababababab",
				"memo":"0x6d656d6f",
				"from":"0x0000000000000000000000000000000000001234",
				"to":"0x0000000000000000000000000000000000005678",
				"gas":"0x5208",
				"gasPrice":"0xf4240",
				"value":"0x0",
				"nonce":"0x1",
				"input":"0x"
			}
		]
	}`), &morphBlock))

	var l1Receipt, morphReceipt rpc.TransactionReceipt
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7e","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","l1Fee":"0x0","logs":[]}`), &l1Receipt))
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7f","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0xa410","l1Fee":"0x64","feeRate":"0x1e8480","tokenScale":"0xf4240","logs":[]}`), &morphReceipt))

	receipts := map[string]*rpc.TransactionReceipt{
		"0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa": &l1Receipt,
		"0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb": &morphReceipt,
	}

	pbBlock, _ := RpcToEthBlock(&morphBlock, receipts, nil, zap.NewNop())
	require.NotNil(t, pbBlock.Header.MorphNextL1MsgIndex)
	assert.Equal(t, uint64(3), *pbBlock.Header.MorphNextL1MsgIndex)
	require.Len(t, pbBlock.TransactionTraces, 2)

	l1Trace := pbBlock.TransactionTraces[0]
	assert.Equal(t, pbeth.TransactionTrace_TRX_TYPE_MORPH_L1_MESSAGE, l1Trace.Type)
	require.NotNil(t, l1Trace.MorphL1MessageTrxInput)
	assert.Equal(t, uint64(2), l1Trace.MorphL1MessageTrxInput.QueueIndex)
	assert.Nil(t, l1Trace.Receipt.MorphTrxOutput)

	morphTrace := pbBlock.TransactionTraces[1]
	assert.Equal(t, pbeth.TransactionTrace_TRX_TYPE_MORPH, morphTrace.Type)
	require.NotNil(t, morphTrace.MorphTrxInput)
	assert.Equal(t, uint32(1), morphTrace.MorphTrxInput.Version)
	assert.Equal(t, uint32(1), morphTrace.MorphTrxInput.FeeTokenId)
	assert.Equal(t, uint64(1000), morphTrace.MorphTrxInput.FeeLimit.Uint64())
	assert.Equal(t, []byte("memo"), morphTrace.MorphTrxInput.Memo)
	require.NotNil(t, morphTrace.Receipt.MorphTrxOutput)
	assert.Equal(t, uint64(100), morphTrace.Receipt.MorphTrxOutput.L1Fee.Uint64())
	assert.Equal(t, uint64(2_000_000), morphTrace.Receipt.MorphTrxOutput.FeeRate.Uint64())
	assert.Equal(t, uint64(1_000_000), morphTrace.Receipt.MorphTrxOutput.TokenScale.Uint64())

	// 2. Non-Morph chains keep Optimism 0x7e, Polygon 0x7f, and ignore OP-Stack l1Fee on receipts.
	var opReceipt, polygonReceipt rpc.TransactionReceipt
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7e","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","l1Fee":"0x1234","logs":[]}`), &opReceipt))
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7f","status":"0x1","gasUsed":"0x5208","cumulativeGasUsed":"0x5208","logs":[]}`), &polygonReceipt))

	opTrace := convertTrx(&rpc.Transaction{Type: 0x7e}, nil, &counter{}, &opReceipt, nil, chainKindGeneric)
	assert.Equal(t, pbeth.TransactionTrace_TRX_TYPE_OPTIMISM_DEPOSIT, opTrace.Type)
	assert.Nil(t, opTrace.Receipt.MorphTrxOutput)

	polygonTrace := convertTrx(&rpc.Transaction{Type: 0x7f}, nil, &counter{}, &polygonReceipt, nil, chainKindGeneric)
	assert.Equal(t, pbeth.TransactionTrace_TRX_TYPE_POLYGON_STATE_SYNC, polygonTrace.Type)
}
