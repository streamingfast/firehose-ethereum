package block

//go:generate go run github.com/abice/go-enum@v0.5.6 -f=$GOFILE --nocomments

// ChainKind identifies chain-specific RPC conventions that share transaction type bytes
// (e.g. 0x7e is an OP deposit or a Morph L1 message, 0x7f is Polygon state sync or MorphTx).
//
// ENUM(generic, morph)
type ChainKind int
