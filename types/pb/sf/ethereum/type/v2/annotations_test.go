package pbeth

import (
	"testing"

	pbfirehose "github.com/streamingfast/pbgo/firehose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestFirehoseAnnotations(t *testing.T) {
	messages := File_sf_ethereum_type_v2_type_proto.Messages()

	field := func(message, name string) protoreflect.FieldDescriptor {
		md := messages.ByName(protoreflect.Name(message))
		require.NotNil(t, md, "message %s", message)
		fd := md.Fields().ByName(protoreflect.Name(name))
		require.NotNil(t, fd, "field %s.%s", message, name)
		return fd
	}

	blockOpts := messages.ByName("Block").Options()
	assert.True(t, proto.GetExtension(blockOpts, pbfirehose.E_Block).(bool))

	assert.True(t, proto.GetExtension(field("Block", "transaction_traces").Options(), pbfirehose.E_Transactions).(bool))
	assert.Equal(t, "call", proto.GetExtension(field("TransactionTrace", "calls").Options(), pbfirehose.E_Element))
	assert.Equal(t, "log", proto.GetExtension(field("TransactionReceipt", "logs").Options(), pbfirehose.E_Element))
	assert.Equal(t, "gas", proto.GetExtension(field("BlockHeader", "gas_used").Options(), pbfirehose.E_Quantity))

	// Must stay un-annotated to avoid double counting / per-transaction gas
	assert.Equal(t, "", proto.GetExtension(field("Call", "logs").Options(), pbfirehose.E_Element))
	assert.Equal(t, "", proto.GetExtension(field("TransactionTrace", "gas_used").Options(), pbfirehose.E_Quantity))
}
