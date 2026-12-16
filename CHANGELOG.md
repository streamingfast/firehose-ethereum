# Change log

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). See [MAINTAINERS.md](./MAINTAINERS.md)
for instructions to keep up to date.

## Unreleased

### Added

- Annotate the `sf.ethereum.type.v2.Block` proto with `firehose/options.proto` options (`block`, `transactions`, `element` for calls and receipt logs, `quantity` for header `gas_used`) so `firehose-core` can export per-block metrics generically. Requires `github.com/streamingfast/pbgo` for the generated code.

### Changed

- Console reader metrics now come from firehose-core's generic console reader (after the next firehose-core bump), update your dashboards and alerts. The old metrics are deprecated, firehose-core still emits them under the `firecore_console_reader_` prefix for now and they will be removed:
  - `console_reader_block_read_count` (now `firecore_console_reader_block_read_count`, deprecated) is replaced by `firecore_reader_block_read_total`.
  - `console_reader_block_total_parse_time` (now `firecore_console_reader_block_total_parse_time`, deprecated) is replaced by `firecore_reader_block_parse_duration_seconds`, a histogram in seconds; its `_sum` series is the total parse time.
  - New block metrics are available: `firecore_reader_block_size_bytes`, `firecore_reader_block_elements{kind}` (`transaction`, `call`, `log`) and `firecore_reader_block_quantity{kind="gas"}`.

- Bump `github.com/streamingfast/firehose-ethereum/types` to include `fee_deduction_call_index`, `main_call_index` and `fee_refund_call_index` on `MorphTrxOutput` ([#295](https://github.com/streamingfast/firehose-ethereum/pull/295)), so `fireeth` serves them for Morph.

### Removed

- Remove the Ethereum-specific console reader and the Firehose protocol 2.x (deep-mind) support, with its normalization and `UpgradeBlockV2ToV3`: `fireeth` now uses firehose-core's generic console reader, which reads protocol 3.x only. `fireeth tools convert-to-v5` no longer converts blocks of version 2.

### Fixed

- Fix a race in the block hub (relayer, firehose, substreams tier1) where streams joining at the same time could overwrite each other's subscription. A stream that lost its subscription got the blocks the hub already held and then no live blocks and no error, so it stayed connected and silent until restarted (bump `github.com/streamingfast/bstream`, streamingfast/bstream#97).

### Security

- Upgrade Ubuntu packages of the Docker image at build time, clears glibc CVE-2026-136270 (fixed in `2.39-0ubuntu8.13`).
- Bump Go to `1.27.5` (clears CVE-2026-97048 and CVE-2026-97050) and `golang.org/x/net` to `0.64.0` (clears CVE-2026-97047).

## v2.26.1

### Fixed

- Fix `tgm://` API-key authentication rejecting every key (`KMSES256` header alg), a regression in v2.26.0 (firehose-core v1.22.1).

## v2.26.0

### Added

- Poller: the block fetchers of `fireeth tools poller` (`optimism`, `arb-one`, `generic-evm`, `firehose-tracer-api`) now report the chain head block number to the block poller. With a firehose-core that includes streamingfast/firehose-core#351, the poller warns `start block is above the chain head block, the poller waits until the chain reaches it` on startup instead of waiting silently.

- Block model: add `fee_deduction_call_index`, `main_call_index` and `fee_refund_call_index` to `MorphTrxOutput` and document the call layout of a Morph MorphTx paying with a fee token. Its root call is a synthetic call that is never reverted, wrapping the fee deduction, the main call and the fee refund (children, in execution order), like an account abstraction transaction. The `TransactionTrace.status` documentation lists it as an exception. `evm-firehose-tracer-rs` must regenerate its bindings.
- Substreams: add `delete_key` and `delete_keys` store host functions so modules can delete exact store keys without the full-store scan of `delete_prefix` ([substreams#1085](https://github.com/streamingfast/substreams/pull/1085)). Deploy tier1, and any remote squasher, no later than tier2: an older tier1 merging a partial file from a newer tier2 keeps keys it should have deleted.

- Poller/tools: `fireeth tools compare-blocks-rpc` (`block.RpcToEthBlock`) now rebuilds Morph L2 blocks from JSON-RPC: sets `BlockHeader.morph_next_l1_msg_index`, tells Morph L1 messages (`0x7e`) and MorphTx (`0x7f`) apart from OP Stack deposits and Polygon state sync, and fills `TransactionTrace.morph_trx_input`, `morph_l1_message_trx_input` and `TransactionReceipt.morph_trx_output`. Requires an `eth-go` that decodes Morph RPC fields ([eth-go#19](https://github.com/streamingfast/eth-go/pull/19)).

### Changed

- Bump `firehose-core` to [v1.22.0](https://github.com/streamingfast/firehose-core/releases/tag/v1.22.0), `substreams` to [v1.28.0](https://github.com/streamingfast/substreams/releases/tag/v1.28.0) and `dgrpc` to `085339f`. See the firehose-core and substreams release notes for the full list. Highlights:
  - Substreams tier1 linear/live streams now send an idle progress heartbeat (every 20s for the first minute, 30s until 5 minutes, then every minute, or `progress_messages_interval_ms` when the client sets it). Final-blocks-only Ethereum streams used to send nothing for ~6.4 minutes between finality bursts, and client-side NATs dropped them silently.
  - Substreams tier1 and tier2 servers now send HTTP/2 PINGs (30s read-idle, 15s ack timeout) on both TLS and plaintext listeners. There is no runtime switch to turn them off. Watch for `timeout waiting for PING response` in the logs.
  - HTTP/2 server settings are no longer ignored on TLS listeners. Effective stream limits are unchanged (250 on TLS, 1000 on h2c).
  - The merger health check reports not serving while the merger is stuck on a hole, substreams-tier1 retries jobs on a tier2 that went silent (`--substreams-tier1-subrequests-disappear-timeout`, default `90s`), and firehose and substreams-tier1 keep streaming when the merger falls behind.
- Bump `payment-gateway` to `14c5cb44d868`. The `tgm://` auth plugin now rejects requests whose JWT reissue is refused by the issuer (disabled or revoked API key, disabled organization), instead of accepting the old token. Issuer 5xx, 429, timeouts and network errors still accept it.

## v2.25.0

### Added

- Substreams: `--substreams-tier1-status-page-template` takes the path to a Go html/template file that tier1 serves to anything doing `GET /` on its endpoint, with the chain name, readiness, liveness and head block (`{{ .ChainName }}`, `{{ .Ready }}`, `{{ .Live }}`, `{{ .HeadBlockNum }}`, `{{ .HeadBlockID }}`, `{{ .HeadBlockTime }}`). A client asking for `application/json` gets the same data as JSON. The file is reloaded when it changes. The page is served whatever the `Accept` header says and is not subject to `--substreams-tier1-enforce-compression`, like `/healthz`.

- `TRX_TYPE_ACCOUNT_ABSTRACTION = 121` in `sf.ethereum.type.v2`, for the account abstraction transaction (type byte `0x79`) of the AA Transaction Type proposal split out of EIP-8130, which Base activates with its Everest upgrade. Its fields are in the new `TransactionTrace.account_abstraction_trx_input`: the nonce key, the payer, the validity window, the metadata, the account changes (an EIP-7702 style delegation, or the creation and configuration of a Keystore account, EIP-8130), the signed calls grouped in phases, each linked to the call that executed it, and the sender's authentication when the sender does not sign with its secp256k1 key. `committed_phases`, in the new `TransactionReceipt.account_abstraction_trx_output`, counts the phases that committed. A transaction of this type can be `FAILED` and still keep the state of the phases that committed before the one that reverted, see the `TransactionTrace.status` documentation.

- `TRX_TYPE_OPTIMISM_POST_EXEC = 125` in `sf.ethereum.type.v2`, for Optimism's post-exec transaction (type byte `0x7d`), which OP Stack chains activate with the Lagoon upgrade. It is a system transaction appended by the block builder: its sender is the zero address, its input is the RLP-encoded post-exec payload, it runs no EVM code (no calls) and its gas used is 0.

### Changed

- Bump `payment-gateway` to `7890dd0c5410`. The `tgm://` auth plugin now sets the `x-auth-*` auth-method headers, so `auth_method`, `auth_jwt_lifetime_bucket`, `auth_jwt_iat` and `auth_jwt_exp` are populated in the incoming Firehose and Substreams request logs, instead of always being empty.

- Bump `firehose-core` to [v1.21.2](https://github.com/streamingfast/firehose-core/releases/tag/v1.21.2) and `substreams` to [v1.27.0](https://github.com/streamingfast/substreams/releases/tag/v1.27.0), with the matching `dauth`. The Firehose incoming request logs, as well as the `incoming Substreams Blocks request` and Estimate logs, now carry `auth_method`, `auth_jwt_lifetime_bucket`, `auth_jwt_iat` and `auth_jwt_exp` ([firehose-core#319](https://github.com/streamingfast/firehose-core/pull/319), [substreams#1039](https://github.com/streamingfast/substreams/pull/1039)), to follow the phase out of long-lived JWTs.

- In `sf.ethereum.type.v2`, `TransactionTrace.morph_tx_config` (`MorphTxConfig`) is renamed `morph_trx_input` (`MorphTrxInput`), `TransactionTrace.morph_l1_message_config` (`MorphL1MessageConfig`) is renamed `morph_l1_message_trx_input` (`MorphL1MessageTrxInput`), and `TransactionReceipt.morph_receipt_config` (`MorphReceiptConfig`) is renamed `morph_trx_output` (`MorphTrxOutput`). The field numbers are unchanged, so blocks already written decode the same, but code using the generated bindings or the JSON field names must use the new names.

- Bump `dstore`: an S3 upload now fails when its reader fails partway instead of storing a truncated object, S3 copies run server-side, and zstd stores accept `compression_config` (level, window, decoder `lowmem` and pool) in the store URL.

- Bump `dsession` to fix two worker counter leaks.

### Fixed

- Blocks built from JSON-RPC (`tools compare-blocks-rpc` and the RPC poller) now set `TransactionTrace.blob_gas` and `TransactionReceipt.blob_gas_used` only for blob transactions (type 3). On OP-stack chains since Jovian, receipts report the transaction's data-availability footprint as `blobGasUsed` on every transaction, which was copied as blob gas.

- `github.com/klauspost/compress` is updated from `v1.20.1` to `v1.20.2` to fix CVE-2026-116591 (High, `zstd` `DecodeAll` crash on crafted input, [GHSA-fpmh-frq8-7rj8](https://github.com/klauspost/compress/security/advisories/GHSA-fpmh-frq8-7rj8)).

- `github.com/go-jose/go-jose/v4` is updated from `v4.1.4` to `v4.1.6` to fix CVE-2026-116587 (High, inefficient algorithmic complexity).

- Bump `eth-go` to [736af9a](https://github.com/streamingfast/eth-go/compare/24d21927f9af...736af9a002ec), which closes the response body when the RPC endpoint answers with an HTTP error status ([eth-go#18](https://github.com/streamingfast/eth-go/pull/18)). Before, every error response (for example a `429` from a rate-limited endpoint) leaked its connection and two goroutines, so Substreams `eth_call` and `eth_getBalance` requests to a failing endpoint grew the open file count until the process hit its limit.

## v2.24.1

### Changed

- With continuous authentication (`?continuous=true` on the `grpc` auth plugin), each continuous `Authenticate` response now refreshes the stream's trusted headers. A stream whose first authentication returned no headers (for example an authenticator that failed open) is metered with its identity from the next continuous call on, instead of without it for its whole lifetime.

- Substreams: Tier2 skips loading dependency stores and compiling WASM modules for a segment once its cached block index proves every module excludes all of the segment's blocks. It still writes the same (empty) output files as before.

- Bump `firehose-core` to [v1.21.1](https://github.com/streamingfast/firehose-core/releases/tag/v1.21.1), `dauth` to [75940c1](https://github.com/streamingfast/dauth/compare/4ab1e1d2ebc3...75940c11f03e) and `substreams` to [5ed941a](https://github.com/streamingfast/substreams/compare/d18ca66fe152...5ed941ac91dc).

## v2.24.0

### Added

- Store URLs, such as `--common-merged-blocks-store-url`, accept `compression_config` to tune how files are written, matching the store's compression: a zstd level with an optional window in MiB (`best`, `better/32`), or a gzip level from `1` to `9`. For example `gs://bucket/merged-blocks?compression_config=best/32`. Files written with any setting are read back without configuration. An invalid value makes opening the store fail.

- On zstd stores, `compression_config` also takes decoder settings, comma separated after the level or alone: `lowmem=false` gives each decoder a history buffer of twice the window, and `pool=<name>` reuses decoders across reads and across every store using that name, in place of the `default` pool. `pool=none` gives each file a decoder of its own. For example `--common-merged-blocks-store-url=gs://bucket/merged-blocks?compression_config=best/32,lowmem=false,pool=blocks` and `--substreams-state-store-url=gs://bucket/states?compression_config=better/16,pool=cache`. Substreams tier2 gets them through the URLs tier1 sends. Reading 100 MiB `best/32` merged blocks files 10 at a time, adding `lowmem=false` to the `default` pool used 70% less CPU and 57% more peak heap. `lowmem=false` only helps files larger than their window plus about 1 MiB.

- `Call.input_truncated` and `Call.return_data_truncated` in `sf.ethereum.type.v2`. They flag the calls whose input was cut to its 4-byte selector, or whose return data was left out, by a tracer that limits how much call input and return data a transaction or block records. A trace without such limits never sets them.

- New `fireeth tools convert-to-v5 <src> <dest> <start> <stop>`, which rewrites merged-blocks files of version 2, 3 or 4 as version 5 blocks. For each block it:
  - removes every gas change and account creation;
  - removes the balance, nonce, code and storage changes whose old and new values are equal;
  - keeps in `Call.keccak_preimages` only the preimages of at most 256 bytes that explain a storage slot written by the same transaction or system call, like the tracers do;
  - gives an ordinal to the calls recorded with a `begin_ordinal` of 0 (the root call of every transaction in version 3 and below), and to the genesis root call recorded with an `end_ordinal` of 0;
  - sets the caller of the `DELEGATE` calls of version 2 blocks to the address of the closest ancestor that is not a `DELEGATE` call;
  - on blocks of version 3 and below, moves the ordinals of the transactions above those of the system calls when both use the same ordinal (blocks before Prague only), copies the root call's return data to `TransactionTrace.return_data`, and sets the input of a root `CREATE` call to the transaction's input;
  - removes the single empty topic of a log without topics emitted by a reverted call;
  - sets `Log.index` to the position of the log among all the logs of its transaction, logs of reverted calls included;
  - renumbers the ordinals of the block as 1, 2, 3, ... in their existing order;
  - applies the call input and return data limits of the tracers, setting `Call.input_truncated` and `Call.return_data_truncated`.

  With `--target-bundle-size`, it writes merged-blocks files of a different number of blocks than the source files (`--merged-blocks-bundle-size`), like `resize-merged-blocks`, in the same pass.

  With `--rpc-endpoint`, it also fetches `Block.withdrawals` on the blocks whose header `withdrawals_root` announces withdrawals that the block does not hold. Chains and block ranges without withdrawals make no RPC call.

  When the source store ends before `<stop>`, it checks for the next source file every 5 seconds until it reaches `<stop>`, so it can run ahead of the chain and catch up as new files are merged.

  The known issues of version 3 that the block alone cannot fix are left as they are, so the output differs from tracer-produced version 5 blocks on those fields. See the command's help for the list.

  On Google Cloud Storage, each merged-blocks file it writes carries the same annotation the merger writes (data size, block count and first block time), read by `firecore tools stats-merged-blocks`. The other `fireeth tools` commands that rewrite merged-blocks files write it too.

- Substreams: `--substreams-tier1-allow-pruned-chain` lets tier1 serve modules (mappers and stores) whose initial block is below `--common-first-streamable-block`, after that block was raised (the chain was pruned). They run from the first streamable block on, and their stores resume from the snapshots taken before the pruning. A request is refused when a store has no snapshot at the first streamable block to resume from, or when a store has no initial block: every store must set one, at or above the first streamable block. Tier2 must run this version before the flag is set on tier1.

- Substreams `eth_call` and `eth_getBalance` calls are now sent in the metering events as `external_calls_eth_call` and `external_calls_eth_getBalance`. A batch counts for as many calls as it contains, and retries are not counted.

- `fireeth tools resize-merged-blocks --fix-misplaced-blocks` rewrites a store where merged-blocks files hold blocks outside of their range, as the empty files of a gap in block numbers can (ex: near-testnet around block 53461716). Each block is written to the file of its own number, with its parent number set to the last block written. A block at or below the last block written is skipped, and one that does not have it as parent stops the process with an error. Without the flag, such a store fails with `contains block ..., beyond the configured bundle size`.

- `fireeth tools substreams prune-states`, `prune-outputs` and `purge`: `--delete-rate` (default `500`) caps deletions per second, `0` removes the cap.

### Fixed

- Firehose and substreams-tier1 now return the sessions they still hold to the session server before exiting, whatever `--common-system-shutdown-signal-delay` is set to. Sessions of requests cut by the shutdown used to be released in the background while the process exited, so they stayed counted against the organization until they expired on the session server, and a client reconnecting right away could be refused with `Concurrent stream limit exceeded`. This applies to session plugins implementing `Close(ctx) error`, which the `tgm://` plugin does.

- Substreams: Fix tier1 requests rejected before their body is read (authentication, compression enforcement) sometimes failing at a load balancer with HTTP 502 or `INTERNAL` instead of returning their error.

- `fireeth tools compare-blocks-rpc`/`compare-oneblock-rpc` no longer report false differences for `header.slot_number` (EIP-7843) and the EIP-4844 blob fields (`blob_gas`, `blob_gas_fee_cap`, `blob_hashes`, receipt `blob_gas_used`/`blob_gas_price`) on Amsterdam-fork blocks. The RPC side of the comparison silently dropped these fields when rebuilding a block from `eth_getBlockByNumber`/`eth_getTransactionReceipt`, because `eth-go`'s RPC types had no fields to decode them into; bumped `eth-go` to pick up the fix and mapped the new fields in `block.RpcToEthBlock`.

- `fireeth tools compare-blocks-rpc`/`compare-oneblock-rpc` no longer report false differences on `set_code_authorizations` (EIP-7702) for transactions carrying a `SetCode` (type 4) authorization list. `eth-go`'s RPC `Transaction` type had no field to decode `authorizationList`; bumped `eth-go` to add it and mapped the tuples in `block.RpcToEthBlock`, recovering `authority` from the tuple's signature the same way the Firehose tracer does. `discarded` stays Firehose-only (it depends on execution-time account state the RPC doesn't expose) and is excluded from the comparison, same as `Calls`/`ReturnData`.

- Substreams: Fix a tier1 panic (`INTERNAL: runtime error: invalid memory address or nil pointer dereference`) on a production-mode request starting past the chain's final block, when that final block falls within the first segment of the request's stores.

- Firehose, substreams-tier1 and the relayer no longer exit with `received 5 consecutive unlinkable blocks` or `cannot link block after reconnection` when they start while the merger is deleting the one-block files of a bundle it just merged.

- `fireeth tools compare-blocks-rpc` no longer panics with a nil pointer dereference when a Firehose transaction trace has no receipt (observed on reth for an Amsterdam transaction that runs out of gas before its root frame). A missing receipt is now reported as a diff instead of crashing the tool.

- `BlockHeader.block_access_list_hash` and `block_access_list_rlp` (added to the proto in v2.23.0) were never actually present in the generated Go code, since `types/pb` wasn't regenerated after the proto change. This made every `compare-blocks-rpc`/`compare-oneblock-rpc` comparison on a block carrying either field fail with an empty, uninformative diff. Bumped `firehose-ethereum/types` to pick up the regenerated code and compare `block_access_list_hash` against RPC's `eth_getBlockByNumber`; `block_access_list_rlp` stays Firehose-only and is excluded from the comparison, same as `Calls`/`ReturnData`.

- `fireeth tools compare-blocks-rpc`/`compare-block-store-rpc` no longer report a `withdrawals` diff on every block carrying EIP-4895 validator withdrawals. `block.RpcToEthBlock` only filled `Header.withdrawals_root` and never populated `Block.withdrawals` from the RPC block, while the Firehose side always has them, so the comparison flagged a difference on every such block.

- `index-builder` no longer silently skips a block's index write on a transient index store error, nor restarts indexing from the configured start block afterwards. Bumped `bstream` and `firehose-core` so `BlockIndexer.Add` returns the write error instead of only logging it, and `EthCombinedIndexer.ProcessBlock` now propagates it. ([firehose-core#288](https://github.com/streamingfast/firehose-core/issues/288))

- Substreams: Fix requests failing with `snapshot "…" does not exist` after `--common-first-streamable-block` was raised, for stores without an initial block. Their snapshots named after the previous first streamable block are now ignored and the store is rebuilt.

- Substreams: Fix dev-mode requests reading blocks below the first streamable block when that block is not a multiple of the segment size.

- Substreams: Fix requests with a cursor being refused with `invalid start block …, must be >= …` when their start block is below the first streamable block. The block the cursor resolves to is what is checked now.

- Substreams: Fix the live back filler (started after a quickload) stopping for the rest of the request when it rewound below the first streamable block, or to a snapshot named after another initial block.

- `index-builder` now serves its health check, over gRPC and HTTP `/healthz`, on `--index-builder-grpc-listen-addr`, which it never listened on.

- Startup no longer lowers the open-files limit (`RLIMIT_NOFILE`) to 24,576 when it can't raise it to 1,000,000 and the current limit is already higher, as in containers without `CAP_SYS_RESOURCE` (k0s: 999,999, containerd 2.x: 524,288). It now keeps the current limit.

- Substreams: Fix wasm calls that fail because the host ran out of file descriptors or memory (for example `Too many open files` while creating an instance) being reported as deterministic errors, which returned `InvalidArgument` and were cached for 1h. They now return `Internal`, and the shared cache runs the call again instead of handing the same error to every stream on that block.

- The tools writing merged-blocks files (`resize-merged-blocks`, `download-from-firehose` and others) now fail instead of writing a block to a file whose range does not hold it. The previous bundle's last block carried into the files of a gap is still written.

- Merger no longer moves canonical one-block files to the forked-blocks store when readers write the same block with a different LIB, as happens on Polygon PoS / Amoy. Only blocks with another ID at the same height are moved.

- The reader now always clamps a decoded block's `lib_num` down to its own block number when the node/plugin reports `lib_num` greater than the block number (invalid; `lib_num` equal to the block number is still valid), logs an error and increments `reader_node_invalid_libnum_clamped_count`, instead of letting the bad value reach the relayer where it moved LIB past head and silently stalled it forever.

- zstd stores (merged blocks, one-block files, substreams states) now close the object's HTTP stream or file when a reader is closed before the end of the file. Streams stopping mid-bundle, at their stop block or when the client goes away, used to leave it open.

- `fireeth tools substreams prune-states`, `prune-outputs` and `purge` no longer fail deletions on GCS with `429 rateLimitExceeded` ("request distribution is too uneven across the key-ranges" or "request-rate on the bucket has ramped up too fast"). They now delete in random order instead of listing order, which sent every concurrent deletion to the same part of the bucket, are capped by the new `--delete-rate` flag, and retry a failed deletion 5 times over several seconds instead of twice over 50ms.

### Changed

- Substreams: production-mode requests disconnected for being more than 2 segments behind the last final block now get `back-processing ended too far behind the last final block of the chain, please reconnect to process the gap in parallel` or `stream fell too far behind the last final block of the chain, please reconnect to process the gap in parallel` instead of `endpoint is shutting down, please reconnect`. Both are still `Unavailable`.

- Apps running in the same process now share one session pool, created from `--common-session-plugin`, instead of each creating their own. With the `local://` plugin, firehose and substreams-tier1 running together now count against the same `max_sessions` and `max_sessions_per_organization` limits.

- Bump `firehose-networks` to `v0.3.0`.

- Subscribers to live blocks (relayer, firehose and substreams subscriptions to live) are no longer disconnected as soon as 100 blocks are waiting for them. On fast chains, a live source pausing for a few seconds and then sending its backlog at once filled those 100 slots before a subscriber could send the first block, disconnecting every subscriber at the same time. A subscriber is now disconnected when it has not caught up for `--common-live-subscriber-catch-up-timeout` (default `30s`), which catches one that is stuck or slower than the chain, or when `--common-live-subscriber-max-buffered-blocks` (default `10000`) blocks are waiting for it.

- The relayer, firehose and substreams-tier1 no longer look up one-block files, nor log `block not linkable after one-block lookup`, when a live source sends a block they already have below LIB. With several `--relayer-source`, this happened every few seconds.

- Substreams: tier2 logs `refusing Substreams ProcessRange request` and the gRPC `finished streaming call with code ResourceExhausted` line at `Debug` instead of `Info`. The `substreams_tier2_rejected_request_counter` metric still counts the refusals by reason.

- Substreams: tier1 handles Ethereum partial blocks about 20x faster, with almost no allocations. It reads the transaction traces straight from the encoded block and drops the ones already sent by copying bytes, instead of decoding and re-encoding the whole block for every partial.

- Merged blocks are read without copying their payload, which halves the memory allocated per merged-blocks file read (25.8 MiB instead of 50.8 MiB for 100 blocks of 256 KiB).

- Go 1.27 or newer is now required to build.

- `fireeth tools resize-merged-blocks` now accepts equal `--source-bundle-size` and `--target-bundle-size` to rewrite merged-blocks files with different settings (ex: compression), after a confirmation prompt (`--force` skips it). It also clears the deprecated `payload_kind` and `payload_buffer` fields from every block written; the block data stays in `payload`.

- `firehose` and `substreams-tier1` launched in the same process now share one forkable hub instead of each holding its own copy of the live blocks; on Solana that saves about 0.5 GiB per process. Firehose still streams complete blocks only.

- The firehose hub keeps as many final blocks as the substreams-tier1 hub: two merged-blocks files worth, at least 200, instead of at least 500. Clients resuming between 200 and 500 blocks below the last irreversible block now read those blocks from merged-blocks files.

- zstd stores (merged blocks, one-block files, substreams states) now read with decoders kept in a process-wide `default` pool when `compression_config` names no pool, and those decoders work on the reading goroutine instead of 4 background ones. Reading 100 MiB `best/32` merged blocks files 10 at a time, that used 6% less CPU and 53% less peak heap; on 2 MiB files, 42% less CPU. `compression_config=pool=none` brings back a decoder per file.

- Firehose, substreams-tier1 and the relayer now detect a relayer or reader that disappears without closing the connection (for example a host reboot) in about 40s instead of 5 minutes. They send gRPC keepalive pings after `30s` without data and drop the connection after `10s` without an answer.

- `fireeth tools poller` prints each `FIRE BLOCK` line 11-15x faster and no longer allocates several times the block size to do it: the line is built once in a reused buffer, with SIMD base64 encoding.

- Bump `firehose-core` to [v1.21.0](https://github.com/streamingfast/firehose-core/releases/tag/v1.21.0), `bstream` to [71724f9](https://github.com/streamingfast/bstream/compare/3dd2b9bd72d7...71724f9213e7) and `substreams` to [d18ca66](https://github.com/streamingfast/substreams/compare/c14100343793...d18ca66fe152).

### Removed

- Removed the `--firehose-discard-partial-blocks` flag. Firehose clients only receive complete blocks, and the hub firehose builds when it runs without substreams-tier1 never receives partial blocks from the relayer, so the flag no longer did anything. Operators setting it must drop it, as an unknown flag stops the process from starting.

### Deprecated

- The `SOURCE_CHAN_SIZE` environment variable, replaced by `--common-live-subscriber-max-buffered-blocks`. It is still used when the flag is not set, with a warning at startup.

### Security

- Bump `golang.org/x/net` to `v0.61.0` to fix CVE-2026-78663 (critical), CVE-2026-78669, CVE-2026-78660 and CVE-2026-78659 (high).

- Bump OpenTelemetry to `v1.47.0` to fix known vulnerabilities.

## v2.23.0

### Added

- New `FIREETH_COMPARE_IGNORE_KECCAK_PREIMAGES_ABOVE_256` (alias `FIREETH_TOOLS_COMPARE_IGNORE_KECCAK_PREIMAGES_ABOVE_256`), which drops `Call.keccak_preimages` entries whose preimage exceeds 256 bytes from **both** blocks before comparing. It lets a node running a tracer that caps the map be compared against one that still emits the large entries, without hiding every other preimage the way `FIREETH_COMPARE_IGNORE_KECCAK` does. Applies to `fireeth tools compare-blocks` and to a reader node in `--reader-node-test-mode`.

- New `fireeth tools remove-large-keccak-preimages <src> <dest> <start> <stop>`, which rewrites merged-blocks files dropping every `Call.keccak_preimages` entry whose preimage exceeds 256 bytes. It brings a range written before the tracer cap in line with one written after it. Preimages carry no ordinal, so nothing else in the block moves and the block version is unchanged.

- New `BlockHeader.block_access_list_hash` and `BlockHeader.block_access_list_rlp` fields for EIP-7928 block access lists, scheduled for the Amsterdam hard fork. Both are ignored in legacy headers; only the hash is committed to by the header itself. `block_access_list_rlp` is experimental, populated for measurement purposes only, and must not be depended on until StreamingFast declares it stable.

- Added Morph specific fields to the Ethereum block model. All of them are unset on every other chain.

  - New `TransactionTrace.Type` values `TRX_TYPE_MORPH` for MorphTx (`0x7f`) and `TRX_TYPE_MORPH_L1_MESSAGE` for L1 message transactions (`0x7e`). The L1 message gets its own value because it shares its type byte with Optimism's deposit transaction but has different semantics.

  - New `TransactionTrace.morph_tx_config` holding the MorphTx fields `version`, `fee_token_id`, `fee_limit`, `reference` and `memo`.

  - New `TransactionTrace.morph_l1_message_config` holding the L1 message `queue_index`.

  - New `TransactionReceipt.morph_receipt_config` holding `l1_fee`, `fee_rate` and `token_scale`.

  - New `BlockHeader.morph_next_l1_msg_index` recording the queue index at which the next block resumes processing L1 messages.

- `--relayer-source` accepts a `retry_interval=<duration>` query parameter (e.g. `my.source:12345?retry_interval=120s`) setting the minimum time between two connection attempts to that source. Use it for a rescuer or fallback endpoint that is expected to be down most of the time, so the relayer does not dial it (and log the failure) every 5s. `retry_interval` must be at least `5s`, and since sources are checked every 5s it is rounded up to the next 5s increment (e.g. `12s` behaves as `15s`). Without it, a source is retried every 5s.

- gRPC clients receive responses up to 2 GiB instead of 1 GiB, and servers send responses up to 2 GiB (bumped `dgrpc`), so a block up to 2 GiB goes from the reader through the relayer to Firehose and Substreams. Request limits are unchanged. External clients need their own receive limit raised to get blocks that big.

- New `--substreams-tier1-cpu-eviction-order` flag (default `dev,prod-cached,prod-catchup`) listing the request classes the CPU eviction may cancel, least important first. A class left out is never cancelled, so **live production requests are no longer cancelled** unless `prod-live` is added to the order. See the `substreams` bump below for the new `prod-cached` class.

- New `--substreams-tier1-max-request-duration` flag (default `0`, no limit). When set, a Substreams request that has run for that long is ended gracefully: its stores are quick-saved (with `--substreams-tier1-quicksave-store`) and the client is told to reconnect. Set it a bit under the stream duration limit of the load balancer serving requests.

- New `--substreams-tier1-squasher-plugin` flag so `fireeth start` can point `substreams-tier1` at a remote store-merge (squasher) process. Empty or `local://` keeps in-process squashing. Production uses `grpcs://host?secret=<token>`: TLS, port defaults to 443, `secret` is sent as the `authorization` header. Plaintext local/dev uses `grpc://host:port`. Extra TLS/plaintext toggles stay on the DSN query string (`insecure=true`, `plaintext=false`).

- Reader: the base64 payload of a `FIRE BLOCK` line (Firehose protocol 3.x) is decoded while the line is read, instead of after the whole line was copied into a string, using the `firehose-core` line splitter, which decodes with `github.com/emmansun/base64` like `fireeth` did before. Reading a block needs about 1.5 times its line size in memory instead of about 3 times. With `--reader-node-debug-firehose-logs`, a `FIRE BLOCK` line is logged as `FIRE BLOCK <header> <payload: N bytes decoded>` instead of its full base64 text.

### Changed

- Documented in `Call.keccak_preimages` that only preimages of 256 bytes or less are recorded. The map is there so a consumer can walk a storage slot back to the expression that produced it, and Solidity's slot derivations are small: 32 bytes for a dynamic array or a long `bytes`/`string`, 64 bytes for a mapping with a value-type key, and 32 bytes plus the key for a `mapping(string => V)`. 256 bytes covers all of those, with room for a 224-byte dynamic key. A larger preimage is a contract hashing its own data, and is dropped rather than truncated, since a truncated preimage no longer hashes back to its key.

- `--reader-node-line-buffer-size` is now the normal size of the line buffer (default 100 MiB, at least 32 KiB). The buffer grows past it in pieces of that size for a longer line, up to `2861913428` bytes: the longest line whose block, with 1 MiB for the message around it, fits in a 2 GiB response. Each time 50 blocks in a row used less than half of it, it shrinks by half, keeping whole pieces and never going below the normal size. A grown buffer stays allocated until it shrinks back.

- `--reader-node-line-buffer-size` outside of `32768` to `2861913428` bytes is now refused at startup instead of being used as is. A reader configured above that range does not start until the value is lowered.

- Bumped `firehose-core` to [v1.20.1](https://github.com/streamingfast/firehose-core/compare/fa9c1e143386...v1.20.1), which needs the `github.com/ShinyTrinkets/overseer` replace directive moved to `github.com/streamingfast/overseer v0.2.1-0.20260917150444-9ebead8ffdef`.

- Bumped `bstream` to [v0.0.2-0.20260921191230-ea57fcbd4fbb](https://github.com/streamingfast/bstream/compare/07a378ae0f74...ea57fcbd4fbb) for the per-source retry interval backing `retry_interval` on `--relayer-source`.

- Bumped `substreams` to [v1.23.0](https://github.com/streamingfast/substreams/compare/1b7d09c2de7b...v1.23.0):

  - Server: production requests that fall far behind the chain are disconnected so they reconnect and back-process the gap in parallel. The main case is a long back-processing: when it finishes, the request would otherwise process everything the chain produced in the meantime linearly on tier1, which can take hours. A production request is disconnected when it is more than 2 segments behind the last final block (rounded down to a segment), checked when back-processing finishes and at every segment boundary while streaming final blocks. It gets the same `Unavailable` "endpoint is shutting down, please reconnect" error as a tier1 restart, so clients reconnecting from their cursor pick up where they left off. Set the `SUBSTREAMS_MAX_LINEAR_HANDOFF_LAG_SEGMENTS` environment variable on tier1 to change the number of segments.

  - Server: the CPU eviction order is configurable. Classes are cancelled in the configured order, highest burn first within a class and oldest first on a tie. A new `prod-cached` class covers production requests that have not processed a block on tier1 yet, only streaming outputs cached by tier2. They run no wasm on tier1, so `--substreams-tier1-cpu-eviction-min-burn-cores` does not apply to them (`--substreams-tier1-cpu-eviction-min-age` still does), and since their CPU cost is unknown, a round of eviction stops right after cancelling one; the next round, after `--substreams-tier1-cpu-eviction-cooldown`, measures what it freed. The `substreams_tier1_evicted_requests_counter` metric gains the `prod-cached` class.

  - Server: per-store lines are logged at `Debug` instead of `Info`: `using mmap KV store`, `using in-memory KV store`, `flushing store at boundary`, `merged partial into full store`, `deleting partial store`. `squashing time metrics` stays at `Info`.

  - Server: the tier1 block hub logs `processing block` at `Debug`, except for one line every 10 seconds kept at `Info` to show progress. `linking live block using one blocks` moves up to `Info`, so a one-block store lookup after an unlinkable live block shows in production logs.

  - Server: tier1 can merge stores on a remote squasher selected by `--substreams-tier1-squasher-plugin`. Empty or `local://` stays in-process. Each remote run is one RPC per store module; if the remote is unreachable that run is squashed locally and later runs stay local until one succeeds. A live remote that returns an application error still fails the request.

### Security

- Bumped `google.golang.org/grpc` to `v1.85.0-dev.0.20260825072537-93e31b48545e`, the commit that fixes CVE-2026-84445. `v1.84.0` is still in the affected range; this pin comes in with `substreams` `v1.23.0`.

## v2.22.0

### Added

- New `--substreams-tier1-cpu-eviction-*` flags letting `substreams-tier1` shed requests when its own cgroup reports the CPU saturated. `--substreams-tier1-cpu-eviction-mode` (default `off`, so nothing changes until you set it) selects what it does: `observe` logs the requests it would cancel without cancelling any, `dev-only` cancels development-mode requests, `full` cancels production ones as well. See the bump above for what a round of eviction does.

  The rest are tunables, each defaulting to the value the eviction was designed around:

  | Flag | Default | Meaning |
  | --- | --- | --- |
  | `--substreams-tier1-cpu-eviction-threshold` | `0.90` | CPU usage above which the instance counts as overloaded |
  | `--substreams-tier1-cpu-eviction-sustain` | `15s` | how long that must hold before it acts |
  | `--substreams-tier1-cpu-eviction-recover-threshold` | `0.75` | CPU usage under which it stops counting as overloaded |
  | `--substreams-tier1-cpu-eviction-recover-sustain` | `30s` | how long that must hold before it advertises itself as ready again |
  | `--substreams-tier1-cpu-eviction-target-ratio` | `0.75` | CPU usage a round of eviction cuts down to, which sizes the round |
  | `--substreams-tier1-cpu-eviction-interval` | `5s` | how often it looks at the CPU |
  | `--substreams-tier1-cpu-eviction-cooldown` | `15s` | minimum delay between two rounds |
  | `--substreams-tier1-cpu-eviction-drain-delay` | `8s` | wait between going unready and the first cancellation, covering the load balancer's routing lag |
  | `--substreams-tier1-cpu-eviction-min-age` | `90s` | requests younger than this are never cancelled, a request being at its most expensive while it loads its stores |
  | `--substreams-tier1-cpu-eviction-min-burn-cores` | `0.05` | requests burning less than this are never cancelled, since cancelling them frees nothing and costs a reconnect |
  | `--substreams-tier1-cpu-eviction-quota-cores-override` | `0` | CPU budget to measure usage against instead of the cgroup's `cpu.max` |
  | `--substreams-tier1-cpu-eviction-nominal-capacity` | `0` | requests a full instance carries; scales the new `substreams_tier1_effective_active_requests` metric and nothing else. `0` takes `--substreams-tier1-active-requests-soft-limit` |

  Thresholds and ratios are fractions of the CPU budget. That budget is the CPU limit the cgroup carries, so an instance running under cgroup v2 with no limit set — `cpu.max` reading `max` — has nothing to compare usage to and logs a warning at startup, leaving the eviction off; `--substreams-tier1-cpu-eviction-quota-cores-override` names the budget yourself in that case, and should stay at or under whatever limit the kernel does enforce, since above it the instance is throttled before the eviction ever fires. Reading the cgroup CPU files failing outright, cgroup v1 included, also logs a warning and leaves the eviction off. Every one of these warnings is only emitted when the mode is not `off`.

- Added `fireeth tools annotate-merged-blocks <gs-store-url>`, which writes the `datasize`, `itemcount` and `timestamp` metadata entries above on merged-blocks files written before the merger did it. Files a previous run already annotated are skipped straight from the listing, so a rerun over a mostly-done store costs one listing and nothing else. `--parallelism` (32 by default) sets how many files are read at once; `--start-block`, `--stop-block`, `--overwrite` and `--dry-run` are supported. Google Cloud Storage only.

- Added `fireeth tools stats-merged-blocks <gs-store-url>`, which reports a merged-blocks store's total compressed and uncompressed size, block count, compression ratio and bytes per block, broken down by month. Nothing is downloaded: every number comes from those three metadata entries, which come back with the listing, so the whole report costs one listing however large the range is. Google Cloud Storage only.

- Added `fireeth tools last-oneblock <oneblocks-store>` which prints the highest block number found among the store's one-block files, as a bare number on stdout, exiting non-zero when the store cannot be listed, holds no one-block file, or a filename does not parse as one.

- Added `fireeth tools substreams purge <state-url>` which deletes substreams module caches that have not been used recently, reading the `last_used*.zst` markers that `substreams-tier1` refreshes on every request it serves. Retention can be per billing plan (`--retention default=30d,pro=30d,scaling=14d,free=3d`), a module folder being kept as soon as one of its markers is within its own plan's retention. Direct tier1 layouts (`<state-url>/<hash>`, `<state-url>/<tag>/<hash>`) and shared network roots (`<state-url>/<network>/substreams-states/<tag>/<hash>`) are both recognized. Supports `--dry-run`, `--scan-only`, `--keep` glob patterns, `--read-marker-contents` for stores whose objects were copied (which resets last-write times), and `--daemon --interval 12h` for unattended purging. See the `firehose-core` changelog for the full details.

- Added `fireeth tools substreams prune-states <store-url> --keep-every <blocks> --truncate-below-block <block>` to delete intermediate store snapshots (`<end>-<start>.kv` files) of modules still in use, keeping the first snapshot of each `--keep-every`-aligned window. Only snapshots whose end block is at or below `--truncate-below-block` are thinned, the most recent snapshot of each module is always kept, and `--minimum-age` additionally spares recently written ones. `substreams-tier1` rebuilds stores from the last remaining snapshot before the requested block (see the bump above), so pruning trades disk space for reprocessing time. Supports `--dry-run`.

- Added `fireeth tools substreams prune-outputs <store-url> --network <network> --truncate-below-block <block> --minimum-age <age>` to delete execution output files (`<start>-<end>.output` under a module's `outputs/` folder) that are BOTH fully below `--truncate-below-block` AND last modified longer than `--minimum-age` ago, the modification time coming straight out of the listing. Module folders carrying an spkg (directly-queried output modules) are kept untouched unless `--output-module-minimum-age` is set. Supports `--dry-run` and `--force`.

### Changed

- Bumped `bstream` to enable parallel one-blocks downloading upon bootstrap or reconnect (very useful on fast chains)

- Bumped `golang.org/x/crypto` to `v0.56.0`, clearing CVE-2026-78662 and CVE-2026-56855 (both HIGH), which the Docker Scout scan of the published image fails on.

- Bumped `google.golang.org/grpc` to v1.83.2, which fixes CVE-2026-84445.

- Bumped `substreams` to [v1.22.1-0.20260903162505-4035f21109ec](https://github.com/streamingfast/substreams/compare/5658911b40ce...4035f21109ec):

  - Server: `substreams-tier1` scheduling no longer slows down as a large backprocessing range progresses. Picking the next tier2 job walked every segment between the squasher and the job frontier on every call, re-checking dependencies that could not have changed, so a run over N segments cost O(N²) in scheduling. The scheduler now keeps, per stage, the lowest segment that may still be pending and the highest segment completed so far, and only looks at the handful of segments those point at. On a 3-stage graph with 4 workers and a squasher three times slower than the jobs, scheduling 8000 segments went from 1.18s to 2.7ms, and now grows linearly with the range. Job order is unchanged.

  - Server: `substreams-tier1` now downloads the next cached execution output files while it streams the current one to a production-mode client. Before, each 1000-block segment was opened, decompressed and sent before the next one was even requested from the object store, so every segment paid a full store round trip on the critical path. Prefetching is bounded per request, with no flag to set: at most 4 segments ahead, holding at most 64 MiB of decompressed data. No size is ever asked of the store, the decompressed size of the last downloaded segment being the estimate for the next ones, and a file bigger than the whole budget turns prefetching off for the rest of the request. Missing files are left to the existing retry loop.

  - Server: `substreams-tier1` now sends each batch of cached execution output on its own goroutine, so decoding the next batch overlaps with compressing and writing the current one. At most one batch is being built while one is sent, and a segment is only reported done once every batch is out, so message order is unchanged. Decoding a batch also copies one less time, the item now aliasing the buffer it was read into.

  - Server: `substreams-tier1` writes the `substreams.spkg` and `last_used` cache markers in the background instead of before the pipeline starts, so those object store round trips no longer delay the first block sent. They run detached from the request with a 30 second timeout: the request neither starts nor exits waiting for them, and a client that disconnects early still leaves its usage marker behind.

- Bumped `substreams` to [v1.22.1-0.20260908190533-360e41fbc42f](https://github.com/streamingfast/substreams/compare/4035f21109ec...360e41fbc42f):

  - CLI: a manifest can now import `sf/substreams/sink/sql/schema/v1/schema.proto` without vendoring a copy of it. The file is a system protobuf, but `protoparse` needs the source on disk to honour its extensions, so an import previously failed with `no such file`. It is now served from an embedded copy, the same way `sf/substreams/options.proto` already was.

  - Server: fixed partial-blocks (flashblocks) streams on a tier1 that is shutting down. The stream now ends with `Unavailable` like a full-block stream does, so the client reconnects elsewhere. It used to stay open but silent, then send an undo signal at each block boundary naming a block the client had never received. An undo signal is also no longer sent for partial-block state whose outputs were never sent.

  - Server: `substreams_tier1_effective_active_requests` could read below `substreams_active_requests`, the metric it is meant to replace as the horizontal autoscaler input. Requests still setting up were counted by one and not the other, so a tier1 instance with requests queued in setup looked emptier to the autoscaler than it was.

- Bumped `substreams` to [v1.22.1-0.20260911133942-1b7d09c2de7b](https://github.com/streamingfast/substreams/compare/360e41fbc42f...1b7d09c2de7b):

  - Server: `substreams-tier1` squashes store partials in runs of up to 1000 segments or 30 s of work per command instead of one segment per command, which capped squashing at about 15 segments per minute on busy backprocessing requests. Segments whose partials are all empty get a copy of the previous full store instead of a merge, server-side on object stores that support it.

  - Server: `substreams-tier1` no longer closes the squasher's cached stores while a squash is still running. When the scheduler stopped early (a tier2 job failed, or the instance was shutting down), the in-flight merge could panic the process or write an empty full store to storage.

  - Server: `substreams-tier1` asks the relayer for every block from its own LIB when it connects or reconnects, instead of the last 2 blocks, so a gap left by a disconnect is filled from the relayer's memory rather than from the one-block store.

- Bumped `dstore` to [v0.2.4-0.20260911133316-3b0685e87595](https://github.com/streamingfast/dstore/compare/56e87480522c...3b0685e87595): S3 `CopyObject` is done server-side (multipart above 5 GiB) instead of downloading and uploading the object back, falling back to the old behaviour on backends answering `NotImplemented` or `MethodNotAllowed`.

- Bumped `firehose-core` to [v1.18.1-0.20260911145235-fa9c1e143386](https://github.com/streamingfast/firehose-core/compare/475a571f0fe2...fa9c1e143386) (untagged, released as `v1.19.0`):

  - Merger: no longer spins when a walk over one-block files keeps hitting the unlinkable-blocks limit. A merger stuck behind a gap in one-block files re-walked and logged `too many unlinkable blocks, continuing to next loop` about ten times per second; it now waits `--merger-time-between-store-lookups` like any other iteration, and the line is logged at `Warn`.

  - Merger: the unlinkable-blocks limit (`bundleSize*4`) can be overridden with the `MERGER_MAX_UNLINKABLE_BLOCKS` env var, for deployments where the default is too tight (e.g. several one-block-file writers per chain).

  - Block poller: `no clients have been working for over 1 minute, still retrying` is only logged when fetches have actually been failing for over a minute, and the per-block lines (`about to fetch block`, `processing block`, `saved cursor`, ...) are logged at `Debug` instead of `Info`.

  - Firehose: the `Blocks` handler logs an `incoming firehose Blocks request` line when a request starts, and the `firehose process completed` line gains `duration`, `time_to_first_data` and `first_sent_block`. Both lines carry `trace_id` and are emitted for every outcome, early rejections and client disconnects included.

  - `reader-node-firehose` no longer re-emits `STEP_UNDO` responses from its upstream endpoint as new blocks; it logs and skips them.

  - Tools: `fireeth tools compare-blocks --fields` prints the protobuf field paths that differ for each mismatched block, and `fireeth tools stats-merged-blocks` gains `--json` and shows the first block of each month.

- Bumped `firehose-core` to [v1.18.1-0.20260902155646-475a571f0fe2](https://github.com/streamingfast/firehose-core/compare/2d13baafe8f2...475a571f0fe2) and `substreams` to [v1.22.1-0.20260902153244-5658911b40ce](https://github.com/streamingfast/substreams/compare/1cffa6c10a8d...5658911b40ce):

  - Server: store snapshots (fullKV files) can now be pruned to save disk space: `substreams-tier1` no longer assumes that a fullKV at block `x` implies that every earlier fullKV still exists. At request start it walks backwards from the first segment needing work, in growing listing windows, until it finds the last block where every store module still has a snapshot, and rebuilds the stores from there. Only snapshots actually seen are reused, and a job is only scheduled once the previous segment of every lower stage is done, so a pruned file is never read. The new `fireeth tools substreams prune-states` command (below) is what does the pruning.

  - Server: a store snapshot deleted while a request that still needs it is running now fails that request with `FailedPrecondition: ... does not exist (it may have been pruned); restart the request` instead of retrying the tier2 job forever. Likewise, a mapper output file deleted after its job completed is re-produced after 30 seconds instead of being waited on forever, and a scheduler deadlock on partials left by an interrupted run (a unit shadowed under one merging a partial from disk) is fixed.

  - Server: the initial store lookup no longer falls back to listing a store's whole history when its last snapshot is far behind: it lists at most a handful of bounded windows.

  - Server: progress messages are sent far less often, the cadence widening with the age of the request — every second for the first minute, every 10 seconds up to 5 minutes, every 30 seconds up to 10 minutes, then every minute — including in the linear phase, which previously sent one every 200ms. Progress messages count as egress like any other response, so a long-running or live request paid for a steady stream of them. `Request.progress_messages_interval_ms` is now honoured (it was validated and then ignored): setting it pins the cadence for the whole request, the 500ms minimum unchanged.

  - Server: `substreams-tier1` now names the usage marker it writes in every module cache folder after the request's plan tier: `last_used_<plan>` (lowercase, e.g. `last_used_pro`), still plain `last_used` when unauthenticated. `fireeth tools substreams purge` reads the plan back from that name to apply a retention per plan.

  - Server: `substreams-tier1` can now evict requests when its CPU is saturated, which the new `--substreams-tier1-cpu-eviction-*` flags below turn on. When its own cgroup reports CPU usage above 90% of quota for 15 seconds, the instance advertises itself as unready to the load balancer, refuses new requests, waits 8 seconds for the balancer to stop routing to it, then cancels enough of the heaviest requests with `Unavailable` to bring usage back under 75% of quota, so their clients reconnect elsewhere. Development-mode requests are cancelled first, then production requests on live blocks, then production requests still catching up from files — a live request burning two cores keeps burning them for as long as it stays connected, while a catching-up one is spending them on work that ends, and cancelling it throws away the segment progress it would have to redo. New `substreams_tier1_cpu_*` gauges and a `substreams_tier1_evicted_requests_counter` report what it sees and does, in `observe` mode included.

  - Server: new `substreams_tier1_effective_active_requests` gauge, meant to replace `substreams_active_requests` as the horizontal autoscaler input on tier1: the higher of the plain active-request count and the number of requests the CPU budget is being spent at. An instance full of expensive requests, or one holding its CPU down by cancelling requests, then reports itself at capacity and the autoscaler adds instances instead of leaving the count looking healthy.

  - Server: the jobs of a tier1 request now reach the tier2 fleet in the order the client will read their output, instead of racing each other for whatever instance has room. A job asks a per-request launch queue for its turn before every request it sends to a tier2, first attempt and retries alike, and leaves the queue as soon as a tier2 takes it. The queue is ordered by lowest segment first and, within a segment, by highest stage, and only its first 20% may dial at all — at least two jobs, at most 15 — the ones behind sending nothing until a job ahead gets in and moves the window up. A job with nothing queued ahead of it dials immediately, so a fleet with room is paced no differently than before. Without this, the segment the client reads first was no more likely to land than one it would only read minutes later, and a whole request could idle behind a single unlucky low segment. Tunable with `SUBSTREAMS_WORKER_LAUNCH_WINDOW_PERCENT` (default `20`) and `SUBSTREAMS_WORKER_LAUNCH_WINDOW_MAX` (default `15`).

  - Server: a tier2 job that fails is no longer retried on a growing 1s-to-5s backoff of its own; every reason to dial again goes through that same queue, so retries keep the request's reading order. A job that could not get in at all (`ResourceExhausted: service currently overloaded`, a refused connection, `Unavailable: no healthy upstream`) waits 100ms, and a job that got in and then failed waits 5 seconds once — if a tier2 then turns it away for capacity, it is back on the 100ms delay with its failure already counted. The counters that end a hopeless request are unchanged: five failures, or two execution timeouts, and neither is charged for a job that never got in. Tunable with `SUBSTREAMS_WORKER_OVERLOADED_RETRY_DELAY` (default `100ms`, was `300ms`), `SUBSTREAMS_WORKER_FAILED_RETRY_DELAY` (default `5s`) and `SUBSTREAMS_WORKER_OVERLOADED_RETRY_JITTER` (default `100ms`, added to a wait so jobs turned away at the same instant do not redial in lockstep).

  - Server: jobs are now scheduled up to twice the request's worker count ahead of the blocks the client is reading, instead of 1.5 times, so a client that reads slowly still keeps the workers busy.

  - Server: `substreams-tier2` logs far less per segment. A large backfill fans out into tens of thousands of `ProcessRange` calls, each of which was writing about ten `Info` lines with no steady-state diagnostic value, enough to raise an instance's log volume by an order of magnitude. The duplicate auth-info log in the response handler is gone, the store-size and exec-output-file-open logs are now `Debug`, and so are the four shutdown-lifecycle logs of the per-request `dmetering` event emitter, which is opened and torn down on every `ProcessRange` call. The benign `http2: server: error reading preface ...: connection reset by peer` logged whenever a client drops a connection mid-handshake against the plaintext/h2c tier2 port is suppressed, like the existing TLS-handshake ones.

  - The merger now records what a merged-blocks file holds on the object itself, as three custom metadata entries written as it uploads each bundle: `datasize`, the file's size once decompressed, `itemcount`, the number of blocks it holds, and `timestamp`, the time of its first block. A listing then tells what a file holds without reading it. Google Cloud Storage only: no other backend keeps custom object metadata a listing reads back, so elsewhere nothing is written and nothing changes. An annotation that cannot be written never fails the merge.

  - `fireeth tools substreams prune-states` and `prune-outputs` delete much faster: deletions now run on their own `--delete-parallelism` (250 by default) instead of sharing the listing's `--parallelism` (16 and 64), each attempt is bounded at 5s instead of 30s, and a failed deletion is retried once after 50ms instead of four times over 7.5s. A deletion that still fails is reported as before and picked up by the next run.

  - `fireeth tools substreams purge`, `prune-states` and `prune-outputs` all skip any module folder carrying a `DO_NOT_PRUNE` file at its root, next to the `last_used*.zst` markers, and report how many folders that spared.

  - `fireeth tools substreams logs connection` now takes its time range via a `--since` flag instead of a positional `[<date-range>]` argument, matching `logs connections`. Both commands' `--since` now accepts the same grammar as `logs reexec`'s date-range argument: a relative duration (`30m`, `2h`, `1d`, `1w`, `"1 day ago"`, …), a single timestamp, or a `<start>/<end>` range.

  - Dependencies: `google.golang.org/grpc` moves from v1.83.0 to v1.83.1, which clears GHSA-vp52-pcj8-j9qc, reported as HIGH: a peer could exhaust server heap by fragmenting HTTP/2 DATA frames.

### Removed

- Removed the `--reader-node-firehose-compression` flag. It has never had any effect: the connection to the upstream endpoint always uses zstd. Operators setting it must drop it, as an unknown flag stops the process from starting.

## v2.21.0

### Added

- Added Ethereum Hoodi testnet (`hoodi`, `eip155:560048`) StreamingFast Firehose and Substreams endpoints (`hoodi.eth.streamingfast.io:443`).
- New `substreams/spkgs/eth-methods-v0.1.0.spkg`, a diagnostic Substreams package exercising the `rpc::eth_call` and `rpc::eth_get_balance` WASM extensions against the endpoints an instance was started with. Each extension gets its own module, `map_eth_call` and `map_eth_get_balance`, so a setup configuring only one of `--substreams-rpc-endpoints` / `--substreams-rpc-get-balance-endpoints` can still be tested, `map_eth_methods` runs both. Those modules also get one WASM binary each, `map_transfers` and `map_eth_methods` sharing a third importing neither extension: a module resolves its imports when it is instantiated rather than when it calls them, so a single binary mentioning both extensions is refused wholesale (`unknown import: 'rpc::eth_get_balance' has not been defined`) by an instance registering only one of them, whatever the module being run. Every block performs at least one single-request invocation and one batched one per method, tunable through the `call_ratio`, `balance_ratio`, `call_batch_size` and `balance_batch_size` parameters. Call targets and queried accounts are resolved out of each block, so the package runs unchanged against any EVM chain; `--network` pins a per chain contract for `mainnet`, `base`, `arbitrum-one`, `optimism`, `matic`, `bsc`, `sepolia` and `hoodi`, and the `call_to` parameter pins an arbitrary one. On a chain quiet enough that a block carries no transfer, or no transaction at all, which regularly happens on a testnet, the target resolution degrades in steps and each report says through `status`, `target_source` and `hints` what it could and could not do, so a quiet chain never reads as a failing endpoint. The packed artifact is committed and is what tools and operators should use, sources live under `substreams/modules/eth_methods`.

- Block comparison: new `FIREETH_COMPARE_IGNORE_WITHDRAWALS=true` which removes every trace of beacon chain withdrawals from both sides before comparing: the `withdrawals` list, the header's `withdrawals_root` and the `REASON_WITHDRAWAL` balance changes, the ordinals of the remaining elements being shifted down accordingly.

- Added flag `--validate-blocks` (`-b`) on `fireeth tools check merged-blocks`, ensures that individual block sequence is checked (reading the content of the merged blocks, instead of just checking by file name). Flag is implied by `--print-stats` and `--print-full`

### Changed

- The block comparison environment variables lose their `TOOLS_` prefix, `FIREETH_TOOLS_COMPARE_IGNORE_<X>` becoming `FIREETH_COMPARE_IGNORE_<X>`. They are not specific to `fireeth tools compare-blocks`: the reader node running in test mode (`--reader-node-test-mode`) sanitizes the blocks it diffs against production with the very same code, so they apply there too. The old names keep working:

  | New name                                              | Deprecated name                                              |
  | ----------------------------------------------------- | ------------------------------------------------------------ |
  | `FIREETH_COMPARE_IGNORE_ORDINALS`                     | `FIREETH_TOOLS_COMPARE_IGNORE_ORDINALS`                      |
  | `FIREETH_COMPARE_IGNORE_GAS`                          | `FIREETH_TOOLS_COMPARE_IGNORE_GAS`                           |
  | `FIREETH_COMPARE_IGNORE_KECCAK`                       | `FIREETH_TOOLS_COMPARE_IGNORE_KECCAK`                        |
  | `FIREETH_COMPARE_IGNORE_NOOP_CODE_CHANGES`            | `FIREETH_TOOLS_COMPARE_IGNORE_NOOP_CODE_CHANGES`             |
  | `FIREETH_COMPARE_IGNORE_REVERTED_CALL_STORAGE_CHANGES` | `FIREETH_TOOLS_COMPARE_IGNORE_REVERTED_CALL_STORAGE_CHANGES` |
  | `FIREETH_COMPARE_IGNORE_SYSTEM_CALLS_ORDER`           | `FIREETH_TOOLS_COMPARE_IGNORE_OPSTACK_SYSTEM_CALLS_ORDER`    |
  | `FIREETH_COMPARE_IGNORE_SYSTEM_CALL_GAS_LIMIT`        | `FIREETH_TOOLS_COMPARE_IGNORE_OPSTACK_SYSTEM_GAS_LIMIT`      |

  The last two also lose their `OPSTACK_` part, because nothing about them is OP-Stack specific. The `0xffff...fffe` caller they key on is the standard system address used by EIP-4788 (beacon roots), EIP-2935 (block hashes) and EIP-7002/7251 (requests), so those system calls exist on Ethereum mainnet since Cancun.

  The `30000000` vs `31566720` system call gas limit difference that `FIREETH_COMPARE_IGNORE_SYSTEM_CALL_GAS_LIMIT` normalizes is not a chain behavior either, it is a client difference visible on every chain: recent `revm` versions (hence reth) set `SYSTEM_CALL_GAS_LIMIT = 30_000_000 + SSTORE_SET_BYTES * CPSB_GLAMSTERDAM * SYSTEM_MAX_SSTORES_PER_CALL` = `31566720` (EIP-8037) for every system call, ungated by the fork it is meant for (Glamsterdam, not activated on any network yet), while geth keeps giving them `30_000_000`. The gas limit of a system call not being consensus visible, this only ever shows up when comparing traces.

- The help output of every command except the root command and `start` no longer prints the global flags in full, they are replaced by a single line pointing at the new `--gh` flag:

  ```
  Global Flags:
        --gh   Show global flags help, 10 global flags hidden
  ```

  Use `fireeth tools print one-block --gh` (or `--global-help`) to display them, either on its own or together with `-h`/`--help`. Long global flag descriptions were pushing a command's own flags out of sight, mostly under `fireeth tools ...`.

- Flags inherited from an intermediate command are now printed in their own help section instead of being mixed into `Global Flags`, so `fireeth tools ...` commands show a `Tools Flags` section with `--output`, `--bytes-encoding`, `--proto-paths` and `--merged-blocks-bundle-size`.

- Bumped `firehose-core` to [develop@2d13baa](https://github.com/streamingfast/firehose-core/commit/2d13baafe8f2) (untagged, released as `v1.18.0`) and `substreams` to [v1.21.1-0.20260820161654-1cffa6c10a8d](https://github.com/streamingfast/substreams/compare/v1.21.0...1cffa6c10a8d):

  - **Operators** `--substreams-tier2-hosted-store-registry-address` is removed: `substreams-tier1` now resolves hosted foundational stores itself and sends the concrete endpoints to `substreams-tier2`, so tier2 never dials the control plane. Remove the flag from your `substreams-tier2` configuration before upgrading, otherwise the process refuses to start on an unknown flag. `--substreams-tier1-hosted-store-registry-address` and `--substreams-tier1-foundational-stores-config-path` are unchanged.

  - Server: new `sf.substreams.rpc.v4.Estimator/Estimate` endpoint on `substreams-tier1`, served over gRPC and Connect at `/sf.substreams.rpc.v4.Estimator/Estimate`. It reports what a Substreams request would cost before running it, without ever sending the data: given a package, an output module, a block range and a sampling percentage (default 1%, capped at 10%), it streams back how many blocks the real request would have to process — stage multiplier included, already-cached segments excluded — and the estimated uncompressed egress for the range. The egress figure is measured rather than guessed: the sample is actually executed on `substreams-tier2` workers and only the *size* of the resulting output cache is read back, from the object store's metadata when it is there, so the data itself is never downloaded. A module graph with stores is only estimated over a range whose store snapshots the endpoint already holds; anything else is refused, naming the part of the range that could be estimated instead, since building the missing stores is the very cost being reported.

    **Operators**: no new flag, the endpoint is registered by `substreams-tier1` itself. It does consume `substreams-tier2` worker capacity while a sample runs — a sample is a real, if small, production-mode request — so an instance serving estimates competes for the same tier2 fleet as its regular traffic.

  - Server: `substreams-tier2` records the uncompressed size of each execution output file it writes as `datasize` object metadata, and the number of items it holds as `itemcount`, so what a segment represents can be known without downloading it. Skipped on object stores where setting metadata means rewriting the object (S3), which falls back to reading the file when the figures are needed.

  - CLI: `substreams estimate` asks the endpoint for the estimate through that new RPC instead of sampling from the client, `--sample-percentage` (max 10) selecting how much of the range the endpoint runs. The previous client-side sampling stays available as `substreams estimate-local`, for endpoints not serving the new RPC.

  - CLI: `substreams auth` opens a browser to pick an organization and an API key instead of requiring a pasted token; the paste flow remains under `--paste`.

  - Server: `substreams-tier1` now restarts itself when its block hub can no longer link live blocks, instead of serving a frozen head forever. When the live source reconnects after a gap, the hub back-fills the missing blocks from the one-block store; those files are deleted once merged, so a gap outliving that retention could never be linked. The hub then kept ingesting live blocks it could never emit, its ForkDB growing without bound while every request handed off at the frozen head and hung indefinitely — and since the head-block metrics keep tracking the live source, the instance still looked healthy. The relayer has guarded against this for a while, tier1 was left on the disabled default.

  - Server: a tier1 request that is still running now logs a bounded summary of **why it is slow** every 5 minutes: where the blocks the client receives come from, how far each stage got and what its jobs are doing, what the external calls cost, the error that killed the last job, and how long the request spent blocked writing to the consumer. Every rate and delta covers a fixed trailing 5 minutes, so two consecutive lines are always comparable. A short hints list names the likely bottleneck when one is confidently detected — a full cache lead and a throttled scheduler are the steady state of a healthy request, not symptoms, so the consumer is only blamed for time actually spent blocked sending to it.

    To keep those stats meaningful while a block is stuck, tier2 now reports failing and in-flight external calls (count, oldest wait, block held up) every 10 seconds instead of only once they return. An `eth_call` retrying against an unreachable endpoint is a single wasm extension call that can last minutes, which tier1 used to see as an idle job with no metrics until the whole segment gave up.

  - Server: foundational-store endpoint resolution moved to the public `dregistry` plugin chain (JSON map → control-plane `sf.registry.v1` → identifier passthrough) instead of an inline private client. Store dials now honor the registry's TLS flag instead of guessing from a `:443` suffix, each identifier lookup times out after 10 seconds so a hung control-plane RPC cannot stall request setup, and resolution success/failure is recorded on the request progress log and as Prometheus metrics.

  - Server: the `incoming Substreams Blocks request` log of `substreams-tier1` now carries a `parallelism` object (requested, granted by the authentication layer, effective count and which of the two capped it, plan tier, stage layer executors) plus `parallel_segment_count` and `stage_count`. A client asking for 300 parallel workers and getting 15 previously left no trace of the negotiation in the logs.

  - Server: the same worker accounting is now also reported once the request ends and while it runs. The `substreams request stats` log gained a `workers` object (`requested`, `granted`, `effective`, `peak`, `pool_exhausted_count`, `pool_rampup_deferred_count`): a high `pool_exhausted_count` with a `peak` well below `effective` means the shared tier2 worker pool ran dry, a case previously only visible at debug level. The periodic `substreams request progress` log gained its own `workers` object, with a hint naming the three ceilings that can cause it — the tier2 fleet being full, the organization's worker quota, or the server's per-session worker cap — since the pool reports a single error for all three.

  - Server: `substreams-tier1` now tells clients how much of a stage is actually usable rather than merely produced. `ModulesProgress.stages` entries gained `ready_up_to_exclusive` (field 3), the chain block number up to which the stage is immediately usable, and `squash_wait_segment_count` (field 4), the number of segments whose partial exists but has not been squashed in yet. `completed_ranges` counts a segment as soon as its partial is produced, so a stage could render 100% covered with substantial work outstanding — and since squashing runs on tier1 it schedules no job and advances no `processed_blocks`, leaving the request looking frozen at 100% with a rate of zero. `SessionInit` gained `segment_block_count` (field 11), the width in blocks of one parallel segment, without which a client cannot turn `squash_wait_segment_count` into blocks.

  - Server: `substreams-tier1` no longer hangs when a request carries a cursor the block hub declines (unknown hash). Instead of falling back to a file source that waits for merged-blocks to cover that block number, it immediately sends an undo-to-LIB.

  - Server: new `context` WASM host module, giving modules a `context::clock(output_ptr)` intrinsic callable at any point during execution, writing the block clock as an encoded `sf.substreams.v1.Clock` (a `{ptr, len}` pair at `output_ptr`, the same convention the `state` getters use). Available on the `wasmtime` and `wazero` runtimes, not on the JavaScript/v8 one. Until now the clock was only reachable by declaring `source: sf.substreams.v1.Clock` as a module input. `context` joins `env`, `state` and `logger` as a namespace WASM extensions cannot register into.

### Deprecated

- `firecore.HideGlobalFlagsOnChildCmd` is now a no-op and prints a deprecation warning when called, remove the call from your chain. Global flags are all hidden behind `--gh` now, hiding a hand-picked subset of them is no longer useful.

### Fixed

- `fireeth tools poll-rpc-blocks` and the RPC block fetcher no longer panic when the endpoint answers with a JSON-RPC `null` block. An endpoint lagging behind the head it just reported through `eth_blockNumber`, or one that pruned the block, returns `null` with no error, which decodes to a nil block that was then dereferenced. Both paths now report it as an error so the caller retries and rotates provider.

- Bumped `bstream`: a Firehose or Substreams request over a range containing an unreadable merged-blocks file no longer hangs. The goroutine reading a merged-blocks file shuts the stream down on failure without ever closing that file's blocks channel, and the consuming loop was a plain `range` over it, so depending on which of the two won the race the request could stall forever instead of returning the error. Found on a store holding a zero-byte merged-blocks file (no DBIN header at all, written by a merger predating the streaming bundle writer); such a file still fails, now deterministically, with `unable to create block reader: unable to read file header: EOF`.

- `fireeth tools firehose-client --print-clock-only` no longer hangs once the stream is done. It printed every block, then waited forever on the response-ordering goroutine that only the block-decoding path ever starts. `--print-cursor-only` already returned early; the clock path now does too.

- The merger no longer crashes at startup when the most recent merged-blocks bundles hold no block. On chains that skip block numbers a whole bundle range can contain nothing, and the merger writes a merged-blocks file with a header and no block so boundaries stay contiguous. Reading the last block back out of such a file returned no block and was then dereferenced. Startup now walks back to the last bundle that actually has a block.

- The merger's `head_block_time_drift` metric no longer moves backwards. The merger reports its head block time from two places: on startup it publishes the last block of the last merged bundle as a reference point, and while running it reports the one-block files it bundles, read asynchronously. Those writes were unordered, so a stale block time could land after a fresher one and hold the drift high until the next block was bundled. The metric now ignores block times older than the one already reported.

- A Firehose `Blocks` request whose cursor points above this instance's head now fails with `Unavailable` instead of sitting silent until the merged-blocks bundle covering that block number is written (about twenty minutes on a chain bundling 100 blocks). We may simply be lagging while another instance already serves that block, so the client should retry rather than discard its cursor. A cursor no source can resolve stays `InvalidArgument`.

- The reader running in test mode (`--reader-node-test-mode`) now shuts down promptly: pending block comparisons against the production endpoint are cancelled when the process starts terminating, instead of draining the whole buffered blocks channel one remote fetch (and its retry backoff) at a time. Comparisons are still completed when the termination comes from reaching `--reader-node-stop-block-num`. The comparator's gRPC connection is also closed on the way out.

- The `firehose` app now restarts when its block hub can no longer link incoming live blocks, instead of hanging every request at a frozen head indefinitely. A live-source gap whose one-block files were already merged away can never be linked, and `head_block_number`/`finalized_block_number` keep tracking the live source, so the process looked healthy throughout.

- Restarting a supervised node process no longer deadlocks the whole superviser. `Start` waited for a previous process still stopping while holding the lock that also guards `IsRunning`, `LastExitCode` and `Stopped`, so a process that never reached a final state — one ignoring `SIGTERM`, or whose children keep its stdout/stderr open — froze every one of those calls forever. Waiting no longer holds that lock, and `Start` now gives up after 30s with an error instead of blocking indefinitely.

### Security

- Bumped `golang.org/x/mod` to `v0.40.0`, fixing CVE-2026-56864 and CVE-2026-56865 (both HIGH), reported against the binary image by vulnerability scanners.

## v2.20.0

### Added

- New `--substreams-tier2-segment-stall-timeout` flag (default `10m`) on `substreams-tier2`: a segment is now killed when it stops processing blocks for that long, the deadline resetting on every block processed. See the `substreams` bump below for why this replaces the fixed execution budget as the primary guard.

- `tools poller`: new repeatable `--provider=<url>[#<name>]` flag, declaring the RPC providers to poll blocks from. The flag order is the priority order: the first provider is the preferred one and the next ones are used as fallback when it errors out. The name, taken after the last `#` of the value, defaults to the URL's host and is what identifies the provider in logs and in `--headers`.

  The `<rpc-endpoint>` positional argument is now optional, so both forms work and can be combined, a positional endpoint always being the highest priority provider, named `default`:

  ```
  fireeth tools poller optimism https://endpoint.example.com 1000

  fireeth tools poller optimism 1000 \
    --provider=https://primary.example.com/v1/key#primary \
    --provider=https://fallback.example.com/key#fallback
  ```

  Duplicate provider names are refused at startup.

- `tools poller`: new `--providers-failback-interval` flag (default `10m`) which periodically re-prefers the declared provider order. The rolling strategy used by the poller is sticky forever, so a single transient error on the preferred provider used to move polling to a fallback provider until the process was restarted, which for a paid fallback endpoint meant paying for it full-time after a momentary blip. Set it to `0` to keep the previous behavior.

### Changed

- **Operators** the default of `--substreams-tier2-segment-execution-timeout` moves from `1h` to `4h`. It is now only an absolute backstop, the new `--substreams-tier2-segment-stall-timeout` being the guard that actually kills wedged segments. If you pinned the flag to a value of your own, raise it or drop the override, otherwise expensive-but-healthy segments keep being killed.

- `tools poller`: `--headers` entries can now be scoped to a single provider by suffixing them with `#<provider-name>`, as in `--headers="Authorization: Bearer xyz#fallback"`. Entries without a `#` keep applying to every provider, so existing invocations are unchanged. An entry scoped to an unknown provider name is refused at startup rather than being silently dropped.

  The provider name is taken after the **last** `#` of the value, so a header value legitimately ending with `#<something>` is going to be mis-parsed. There is no escaping syntax.

- `tools poller`: a malformed `--headers` entry (no `:` separator, or an empty key) is now refused at startup instead of being silently ignored, which used to make the endpoint reject requests for a missing credential that looked like it had been provided.

- `tools poller`: `--headers` no longer splits its value on commas, it declares a single header and is repeated to send more than one. A header with a comma in its value (`-H "Accept-Encoding: gzip, deflate"`) used to be split into `Accept-Encoding: gzip` and a ` deflate` fragment that was silently dropped, which combined with the startup validation above would now have refused to start. Passing several headers in a single comma-separated `--headers` value no longer works, use one flag per header.

- `tools poller`: block fetch errors now name the provider they came from (`provider "primary": ...`) and rolling to a fallback provider is logged as `rolling to next RPC provider` with the `from_provider` and `to_provider` names.

- `tools poller`: the `launching firehose-ethereum poller` log line now reports the providers by name with their URL redacted (`rpc_providers: ["primary=https://primary.example.com/redacted"]`) instead of printing the full endpoint URL, which leaked the API key embedded in it in cleartext.

- Bumped `firehose-core` to [v1.17.0](https://github.com/streamingfast/firehose-core/releases/tag/v1.17.0):

  - RPC: `rpc.Clients` now tracks a provider name per client (`AddNamed`, `Names()`), failed attempts are attributed to their provider in the returned error (`provider "<name>": <error>`), and each roll to another provider is logged at `warn` with `from_provider`/`to_provider`. A given `from -> to` roll only warns again after 30s have elapsed, so a permanently down provider does not warn on every single call.

  - RPC: new `rpc.Clients.Reset()` bringing the rolling strategy back to the pool's declared order, so the next call goes to the primary provider again. Without it, a `StickyRollingStrategy` that rolled to a fallback after a single transient error stayed on that fallback until the process restarted.

  - RPC: fixed a data race where `rpc.Sort` read the clients pool without holding the lock, and fixed a client added to the pool during a `Sort` round being silently dropped.

  - `fireeth tools substreams logs connection`: explicitly passing `--logs=false` now skips the final `Logs` section altogether, printing neither the prompt nor the Cloud Logging console link. Omitting the flag keeps the previous behavior (prompt, falling back on the console link).

- Bumped `substreams` to [v1.21.0](https://github.com/streamingfast/substreams/releases/tag/v1.21.0):

  - Server: tier2 now aborts a segment when it **stops making progress** rather than when it exceeds a fixed time budget. The new stall timeout (10 minutes by default, `--substreams-tier2-segment-stall-timeout`) resets on every block processed, and the pre-existing segment execution timeout (`--substreams-tier2-segment-execution-timeout`) is kept only as an absolute backstop, its default raised from 60 minutes to 4 hours.

    The old fixed budget was fatal to expensive-but-healthy workloads: a segment making thousands of `eth_call` per block could take slightly longer than 60 minutes while still advancing block by block, get killed, and — since a killed segment is never cached — have its retry redo the same work and hit the same wall. Such a request could never complete, no matter how many times it reconnected. A stalled segment is still killed promptly, and since a single block is already bounded by the block execution timeout (`--substreams-block-execution-timeout`, 3 minutes by default), the stall timeout cannot be tripped by one legitimately slow block.

    The `request active for a long time` log gained a `since_last_progress` field, and a segment killed for stalling now reports `request stalled, no block progress` instead of `request active for too long`.

  - Server: new `substreams_undo_signal_distance_blocks` prometheus histogram, observing how many blocks each `BlockUndoSignal` sent to clients reverts, labeled by `source` (`reorg` when a fork is seen while streaming, `cursor_resolution` when the cursor of an incoming request points to a block that was reorged out). Its `_count` gives the total number of undo signals sent; subtracting the `le="5"` bucket from it gives the number of large ones. Undo signals reverting more than 5 blocks are also logged as a warning with `trace_id`, `head`, `revert_up_to`, `distance` and, on the `cursor_resolution` path, the client `cursor`.

  - Server: tier2 no longer logs `tls: first record does not look like a TLS handshake` errors from plain-HTTP health probes / load balancers hitting a TLS port (same suppress list as the existing EOF and connection-reset handshake noise).

  - Server: a tier1 shutdown happening while a request was still in its parallel backprocessing phase was reported to the client as `Internal` instead of `Unavailable`, so clients did not see the reconnect signal during a tier1 rollout.

- Substreams RPC calls (`eth_call` and `eth_getBalance`) now reuse their HTTP connections instead of opening a new one for every batch.

  Connections were explicitly never reused, so each batch paid a full DNS resolution, TCP handshake and TLS handshake before the endpoint did any work, which on a remote provider easily adds 100ms or more per batch. The connection pool is now also held by the extension itself rather than by the RPC engine, since Substreams builds a new engine for every tier2 job: a per engine pool could never be reused across jobs, and left its idle connections behind when the job ended.

  Use `--substreams-rpc-max-idle-conns-per-host` (default `100`) and `--substreams-rpc-idle-conn-timeout` (default `90s`) to size the pool. Note that Go's own default of 2 idle connections per host is far too low for this workload, hence the higher default.

  Set `--substreams-rpc-disable-keep-alives` to restore the previous behavior. This is only needed when a single endpoint hostname fronts a pool of nodes through round-robin DNS and spreading the load across them matters more than the handshake cost.

## v2.19.1

### Added

- New `finalized_block_number{app}` metric, reported by `reader-node`, `reader-node-stdin`, `reader-node-firehose`, `relayer`, `firehose`, `merger` and `block-indexer`. Paired with the existing `head_block_number{app}`, it lets dashboards show how far behind finality each app's head is, as `head_block_number - finalized_block_number`. The `merger` and `block-indexer` only ever process final blocks, so they report the same value for both.

- `tools substreams logs connection`: new final `Logs` section which asks whether the full logs should be printed (defaults to yes when you just hit enter) and, when declined or when running non-interactively, shows a Cloud Logging console link scoped to the request's own time window instead.

- `tools substreams logs connection`: new `--logs` flag printing every log line of the request (tier1 and tier2 alike) in the final `Logs` section instead of the console link, rendered as `<time> <severity> <logger> <message>` with the remaining fields listed one `<key>: <value>` per line under it, numeric duration fields (`duration`, `parallel_duration`, `time_to_first_data`, ...) being shown as human durations. Use `--logs-limit` (default `500`, `0` disables) to control how many of the most recent lines are printed.

### Changed

- Bump `substreams` to [v1.20.3](https://github.com/streamingfast/substreams/releases/tag/v1.20.3).

- Bumped `bstream` for `forkable.WithFinalizedBlockNumMetric`, the option backing the new `finalized_block_number` metric on the `relayer`.

### Security

- Bumped `google.golang.org/grpc` to `v1.82.1`, fixing GHSA-hrxh-6v49-42gf (HIGH, CVSS 8.8), an uncaught exception reachable from the network.

## v2.19.0

### Added

- New `--common-merged-blocks-bundle-size` flag (default `100`, must be a positive multiple of 100) setting the number of blocks per merged-blocks file for the whole process: the merger writes bundles of that size and every reader (firehose, substreams-tier1, cursor resolution, single-block fetch) expects files of that size. substreams-tier1 forwards the value to tier2 on each subrequest, so a shared tier2 fleet can serve chains with different bundle sizes (upgrade tier2s first). The value must match the files actually present in the store; see `devel/bundle1000/` for a working 1000-blocks example.
- New `fireeth tools resize-merged-blocks <source> <destination> <start> <stop> --source-bundle-size=100 --target-bundle-size=1000` command rewriting a merged-blocks store to a different bundle size (both up- and down-sizing, sizes must divide evenly, start/stop must be aligned on target boundaries).
- Tools: new shared `--merged-blocks-bundle-size` flag (default `100`) on `tools` subcommands reading or writing merged blocks (`check merged-blocks`, `print merged-blocks`, `compare-blocks`, `merge-blocks`, `unmerge-blocks`, `upgrade-merged-blocks`, `download-from-firehose`, `fix-bloated-merged-blocks`, ...). The value is validated up-front (must be a positive multiple of 100) so an invalid size fails with a clear error instead of a later panic.
- `fireeth tools fix-ordinals|fix-any-type|remove-gas-changes|fix-withdrawals|find-unknown-status`: now honor the shared `--merged-blocks-bundle-size` flag so these tools can operate on merged-blocks stores with non-100 bundle sizes.
- merger: new `--merger-prune-one-block-files-after` flag (default `100`) controlling how many blocks below the last merged block one-block files are kept before deletion. Raise it so a relayer/firehose that briefly falls behind can still find the one-block files needed to bridge the gap and relink, instead of getting stuck in a reconnect loop or dying with `cannot link block after reconnection, restart required`. Clamped to a minimum of `100` (the bundle size) to preserve the safety margin against deleting not-yet-merged files.
- New `--substreams-tier1-store-size-limit` flag (default `0` = 1GiB) overriding the store size limit (in bytes) for tier2 stores; the value is forwarded from tier1 to tier2 on each subrequest. Replaces the removed `SUBSTREAMS_STORE_SIZE_LIMIT` environment variable, which no longer needs to be set on tier2.
- New `--substreams-stores-backend` flag (default `memory`) on `substreams-tier1` and `substreams-tier2`, selecting the FullKV store KV backend: `memory` (Go heap) or `mmap` (bbolt-backed, opt-in — reclaimable under memory pressure, see the `substreams` bump above).
- New `--substreams-stores-scratch-space` flag (default `{sf-data-dir}/substreams/stores-scratch`) for the local scratch directory used by store KV backends (e.g. the `mmap` bbolt files). Must be on a local NVMe SSD when using `mmap`.

### Changed

- The firehose and substreams-tier1 hubs now keep `max(500|200, 2 x merged-blocks bundle size)` final blocks in memory so the joining source can hand off from a merged-blocks file boundary.
- A merged-blocks reader now fails fast with a clear error when a file contains blocks beyond the configured bundle size (e.g. reading a 1000-blocks store with the default of 100).
- Bumped `firehose-core` to [v1.16.0](https://github.com/streamingfast/firehose-core/releases/tag/v1.16.0).
- Bumped `substreams` to [v1.20.1](https://github.com/streamingfast/substreams/releases/tag/v1.20.1).
  - Server: new opt-in mmap (bbolt-backed) store backend, selectable via `--substreams-stores-backend=mmap` (default `memory`). It keeps FullKV store data in a memory-mapped file so cold pages are reclaimable by the kernel under memory pressure, instead of pinning everything on the non-reclaimable Go heap — this addresses production OOMs with large or highly concurrent stores. The in-memory backend remains the default and is byte-for-byte unchanged; mmap is validated to produce identical output. **The scratch-space directory holding the bbolt files (`--substreams-stores-scratch-space`) must live on a local NVMe SSD**: the store is continuously read and written through the mmap and the kernel pages it straight to that file, so a slow or network-backed disk (EBS-class, NFS) turns store operations into an I/O bottleneck and negates the benefit.
  - Server: store quicksave/quickload now run up to 8 stores concurrently instead of one at a time, and quicksave streams the store lazily and unsorted (one KV entry at a time, no key sort/allocation) instead of buffering the whole serialized store, lowering peak memory and save time for large stores. On-disk format is unchanged; quickload is order-independent.
  - Server: tier1 store loading at request start now loads up to 8 stores concurrently (size probe + download/decode) instead of one at a time.
  - Server: cached deterministic errors now expire. Each error file carries a write timestamp in its name (`errors.<block>.<hash>.<unix>`), and on read tier1 discards any error older than `SUBSTREAMS_DETERMINISTIC_ERROR_MAX_AGE` (Go duration, default `1h`) and retries execution. Legacy error files without a timestamp are deleted on read.
  - Server: canceled store loads now abort promptly instead of reading the entire (multi-GB) store file into the heap before returning, so a canceled/disconnected request stops hydrating immediately and no longer transiently pins gigabytes of store data.
  - Server: a Blocks request whose start block resolves (from a cursor) to exactly the exclusive stop block now completes cleanly instead of returning `InvalidArgument: start block and stop block are the same`. This previously surfaced as a fatal, non-retryable error to clients that reconnected with a cursor sitting on the last block of the range after a transient disconnect. Raw (cursor-less) requests with `start == stop` still return the InvalidArgument as before.
  - Server: client disconnects (`context canceled`) on a tier1 Blocks stream are no longer logged as `WARNING`/`ERROR` with `code Unknown`; they now resolve to `codes.Canceled` and are logged at Debug/Info as intended.
  - Server: store quicksave now also triggers on client disconnect (context canceled), not only on graceful server shutdown, so a reconnecting client can resume without reprocessing. Only applies to production-mode requests.
  - Server: quicksave block count now counts settled blocks (normal or last-partial) instead of skipping partials entirely, so quicksave arms correctly on flash-block chains; the minimum sent-block threshold before a quicksave triggers was raised from 25 to 50.
  - Server: the `substreams request stats` log now includes the last block sent to the client (`last_sent_block_num`, `last_sent_block_id`, `last_sent_block_time`), and quicksave/quickload logs now report their duration (`save_duration` / `load_duration`).
  - Server: `tier1` calls to hosted foundational stores now forward the `x-organization-id` identity header (alongside the existing trusted headers), so a store's internal trust-based listener can authorize the request without an end-user JWT. This fixes `Unauthenticated: required authorization token not found` errors when reading from hosted foundational stores resolved via the control-plane registry.
  - Server: foundational store calls that fail with authentication errors, organization id mismatch, or prolonged unreachability now bubble up to the user as a non-deterministic (uncached) error instead of retrying until the global deadline. Transient unavailability is still retried (~30s) to absorb blips and rolling restarts.
  - Server: on a linear resume from a cursor, tier1 now emits the client session (trace id) and starts keepalives *before* streaming the quicksave files into the stores, instead of after. Decoding a large store from a cold/remote quicksave can take a long time and previously ran with zero output, risking a gateway/client idle-timeout before the trace id ever arrived; the store files are opened (existence-checked) first, then streamed once the session is sent.

### Fixed

- `fireeth tools compare-blocks` with `FIREETH_TOOLS_COMPARE_IGNORE_NOOP_CODE_CHANGES=true` no longer reports spurious `executed_code` differences. The noop-code-change sanitizer was force-setting `call.ExecutedCode = true` on any call carrying a noop code change (`OldHash == NewHash`, e.g. an EIP-7702 delegation revoke/re-delegate). Because the sanitizer runs per-block on each stream independently, this fired only on the side that actually emitted the noop code change, manufacturing an `executed_code` diff where the raw blocks agreed.
- Bumped `dstore` to send S3 request checksums when the target bucket/endpoint requires them, fixing writes that failed against S3-compatible stores enforcing `x-amz-sdk-checksum-algorithm` on uploads.
- `fireeth tools print merged-blocks <store>` no longer truncates its output when a merged-blocks file is missing (open range with no explicit stop, or a bounded range extending past the last available file): with the bumped `bstream` dependency it now prints every available block first, instead of discarding in-flight files on an async shutdown. On an open range it caps the stream at the last available merged-blocks file (found with an `O(log n)` existence probe rather than a full store listing) so it stops cleanly instead of erroring on the expected-missing next file. Also fixes an off-by-one that stopped one block early on a closed range, and a potential unsigned underflow when a closed range ends at block 0.

## v2.18.0

- Bumped to [substreams@v1.19.0](https://github.com/streamingfast/substreams/releases/tag/v1.19.0)
  - Server: `tier1` forkable hub now logs under the `tier1` logger instead of the generic `bstream` package logger, so `processing block` (and related hub) log lines are correctly attributed to the component (requires bstream `hub.WithLogger`).
  - Server: per-block execution timeouts (`--substreams-block-execution-timeout`) are no longer silently swallowed when a WASM host-function panic (e.g. wasmtime) coincides with the deadline. Previously, `recoverExecutionPanic` would return `nil` instead of `CodeDeadlineExceeded`, causing the offending block to be skipped and the stream to complete successfully.
  - added more metrics to identify time spent squashing
  - Server: the tier1 job scheduler no longer slows down on very large reprocessings (100_000s of segments). Both `NextJob` and `AllStoresCompleted` used to rescan the whole completed-segment prefix on every scheduling event, making job selection O(segments²) over a run; they now advance a forward-only cursor and are O(1) amortized.
  - Server: `UpdateStats` (progress reporting) now builds each stage's ranges in a single sort-free pass instead of one map+sort per stage every second.
  - Server: removed per-message overhead in the scheduler event loop — the debug-state env var is read once at startup instead of on every message, and the per-message debug log no longer builds its fields when debug logging is disabled.
  - Server: the cached-output streaming buffer now appends and checks for flushing under a single lock per block.

## v2.17.5

### Changed

- Bumped `dstore`: S3 store now suppresses the SDK's checksum validation warnings (sets `DisableLogOutputChecksumValidationSkipped` to `true`) and updates the AWS S3 SDK to a newer version.
- Substreams: the tier1 job scheduler no longer slows down on very large reprocessings (100_000s of segments). `NextJob` and `AllStoresCompleted` used to rescan the whole completed-segment prefix on every scheduling event (O(segments²) over a run) and now advance a forward-only cursor (O(1) amortized). Progress reporting (`UpdateStats`) builds each stage's ranges in a single sort-free pass, the scheduler event loop drops per-message overhead (debug-state env var read once at startup, debug log fields built only when debug logging is enabled), and the cached-output streaming buffer appends and checks for flushing under a single lock per block.
- Substreams: `SUBSTREAMS_STORE_SIZE_LIMIT` is now passed from tier1 to tier2; when set on tier1 it overrides the tier2 env var value.

### Added

- Relayer: new per-source prometheus gauge `source_head_block_time_drift{app="relayer",source=...}` reporting the number of seconds since the last block received from each source. The drift is computed at scrape time, so it keeps growing while a source is silent.
- Reader: two prometheus gauges to watch how close blocks read out of the node are to the `reader-node-line-buffer-size` hard limit: `reader_node_max_read_block_size_bytes` (high-water mark of the largest line/block read) and `reader_node_line_buffer_size_bytes` (the configured limit).

### Fixed

- Substreams: fix resolution of 'partial' cursors
- Substreams: fix some edge cases with partial blocks that would prevent proper detection of invalid partials that need to be undone, or causing spurious UNDO events.
- Substreams: fix `Sinker.requestActiveStartBlock` not being set when the handler implements `SinkerSessionInitHandler`, which previously caused `ProgressMessageLastContiguousBlock` to be incorrect for production-mode mapper stages.
- Substreams: detect reorgs in executed partial blocks even when the transaction hashes are identical. Previously a recomputed block whose only difference was its state (same, equally-ordered transactions) was not detected as replaced, so no reorg was triggered; more block fields are now validated to catch this.

### Added

- `tools poller`: new `--block-fetch-batch-size` flag (default 1) that fetches multiple blocks in parallel ahead of the cursor, while still firing them to stdout strictly in order. Speeds up ingestion on chains with large blocks.

## v2.17.4

### Changed

- `reader-node-firehose`: if the persisted cursor in the state file points to a block older than `--reader-node-start-block-num`, the cursor is now discarded (with a warning log) and the syncer restarts from the configured start block. Previously the stale cursor was always honored.
- Bumped `golang.org/x/net` to `v0.55.0` and `golang.org/x/crypto` to `v0.52.0` (along with `x/sys`, `x/term` and `x/text`) to pick up the latest security fixes.

### Fixed

- Substreams: fix tier1 not forwarding the subrequest secret key to tier2 in the live backfiller, which could cause backfill jobs to fail authentication against tier2 when the tier2 secret key was configured.
- Substreams: per-block execution timeouts are now surfaced as a `DeadlineExceeded` gRPC error instead of being silently swallowed (and the affected block dropped). Previously a deadline-exceeded panic during block execution could be caught by the generic context-cancelled handler, so the timeout was hidden and the block silently skipped.
- Substreams: stop the `progressBlockRate` janitor goroutine when closing the sink stats, fixing a goroutine leak.
- `payment-gateway`: fix a nil-pointer panic in session `Release` when `sessionInfo` is `nil`.

### Added

- `tools relayer write-one-blocks` New command to write one-block-files directly from the relayer. Can write partial blocks too, for comparing.
- `tools check one-blocks`: New command that walks one-block files in streaming mode and reports issues inline as they are detected: available block ranges (printed as `✅ Available blocks in range [#X to #Y]`), missing block ranges (printed as `❌ Missing blocks in range [#X to #Y]`), forks (multiple distinct IDs at the same height), and parent-chain continuity breaks. Available and missing ranges are printed interleaved so the full picture of which blocks exist and which are absent is immediately visible. Uses the finalized block number (`LibNum`) embedded in each file to prune internal state so it does not grow infinitely. Progress is reported with an automatic ladder (every 10K below 100K processed, every 100K below 500K, every 500K below 1M, then every 1M); pass `--progress-each N` to override with a fixed cadence. The final summary ends with a colour-coded `Status : ok` (green) or `Status : broken` (red) line.
- Substreams: added more metrics to identify time spent squashing

## v2.17.3

### Removed from docker image

* The 'grpc_health_probe' binary is no longer included in the docker image. You can use the HTTP '/healthz' endpoints instead or use your own GRPC poller.

### Added

- `merger` and `relayer` now expose an HTTP `/healthz` endpoint on a dedicated port via the new `--merger-http-healthz-addr` (default `:10013`) and `--relayer-http-healthz-addr` (default `:10018`) flags. Set the flag to an empty string to disable. The endpoint returns HTTP 200 when the service is ready and 503 otherwise (including during the `common-system-shutdown-signal-delay` graceful-shutdown window).

### Substreams

* **Index optimisation**: Optimized `ClockDistributor` to skip blocks earlier and faster when using block filter.
* Fix server-side bug that would cause Blocks request to fail after a few retries with 'load full store (...) load store stream: opening file for streaming: not found' when depending on a store that is being merged slowly
* add substreams_tier2_max_concurrent_requests and substreams_tier1_active_requests_hard_limit metrics to prometheus

## v2.17.2

### Added

* The `sf.ethereum.type.v2.BlockHeader` Ethereum Block message has been enhanced with support for `slot_number` field scheduled to inclusion in upcoming hard-fork.

### Changed

* Made `sf.ethereum.type.v2.BlockHeader#parent_beacon_root` `optional` like it should have been since the beginning. On chains without Prague active, this will be empty `nil/null/None`.
  * This will change the generated Protobuf language bindings usually to become a pointer type (or `Optional` in Rust), handle it properly usually the same way you would with if it was an empty array of bytes.

* Made `sf.ethereum.type.v2.BlockHeader#requests_hash` `optional` like it should have been since the beginning. On chains without Prague active, this will be empty `nil/null/None`.
  * This will change the generated Protobuf language bindings usually to become a pointer type (or `Optional` in Rust), handle it properly usually the same way you would with if it was an empty array of bytes.

* Library `dsession` bumped to latest version which brings:
  * Bug fixes around session handling at scale.

* Library `dstore` bumped to latest version `v0.2.3` which brings these changes:
  * GCS store: disable gRPC DirectPath when both a project is set and `client_protocol=grpc` is used, preventing connection issues in that configuration.
  * S3 store: share a single HTTP transport across all store clones for proper HTTP/2 multiplexing, replacing the previous per-clone transport that broke connection sharing.

## v2.17.1

### Updated

* Library `dstore` bumped to latest version which brings these changes:
  * GCS store: opt-in gRPC transport via `client_protocol=grpc` query parameter (e.g. `gs://bucket/path?client_protocol=grpc`). Defaults to the existing HTTP client; the gRPC client is selected only when this parameter is explicitly set.
  * S3 store: `storageClass` query parameter is deprecated in favour of `storage_class`; a warning is logged when the old form is used. `storage_class` query parameter as the canonical snake_case name for `storageClass`.
  * S3 store: each store clone now gets its own transport for failure isolation; adds `ResponseHeaderTimeout` to prevent hung requests and configures HTTP/2 health checks via `x/net/http2`; default connection pool sizes are reduced.

### Fixed

* Substreams: Fix server-side bug that would prevent forkableHub from correctly updating metrics when receiving partial or out-of-order blocks

## v2.17.0

* Added `--shift-ports` global flag that shifts all Firehose service port numbers by a given offset, useful for running multiple instances on the same machine without port conflicts. Both server listen addresses and internal client connection addresses are shifted so wiring stays consistent. Infrastructure ports (Prometheus metrics, pprof, log-level-switcher) are also shifted. Example: `fire{chain} start --shift-ports 100` shifts all ports by +100.
* Added `--merger-max-merging-threads` (defaults: 4) so that the merger can merge blocks in parallel (still using way less RAM than previous one-block-preloading method)
* S3 store: configurable HTTP connection pool via `DSTORE_S3_MAX_IDLE_CONNS`, `DSTORE_S3_MAX_IDLE_CONNS_PER_HOST`, `DSTORE_S3_IDLE_CONN_TIMEOUT` env vars

### Changed

* Removed parallel preloading of one-block-files to reduce RAM usage when merging big blocks.

> [!NOTE]
> With this change, HEAD block timestamp is now updated maximum every 5 seconds instead of at every block, by reading the first 500 bytes of the last one-block-file.

### Fixed

* S3 store: fixed goroutine leak caused by connection pool exhaustion on single-host S3 stores (e.g. MinIO); HTTP body is now explicitly drained and closed, and the transport is configured with `MaxIdleConnsPerHost=100` by default

## v2.16.2

* Fix substreams support for requests with 'application/grpc-web*' content-type (old connectweb library)

## v2.16.1

* Fix substreams/firehose endpoints detection of supported compression: do not fail on 'algo;q=x.y' syntax
* Fix relayer failing to get back to live if reader blocks are unlinkable after a long period, and merger has removed one-blocks: it will now shutdown in that case, so it can be restarted.
* Fix substreams tier2 jobs behind load balancer: will now retry forever on 'Unavailable: no healthy upstream' errors
* Add `substreams-tier2-authenticator` flag to specify the authenticator to use for tier2 requests. Can be 'trust://' (default, same as previous behavior) or 'secret://<key>'
* Add `substreams-tier1-subrequests-secret-key` flag to specify the secret key to use for tier1 subrequests authentication when using 'secret://' authenticator on tier2
* Add `reader-node-grpc-secret-key` flag to specify the secret key to use for reader node gRPC authentication
* Add `?secret=...` parsing to `relayer-source`s
* Add Prometheus metrics for reader test mode: track blocks compared, success/failure counts, and success/failure percentages for easy monitoring at interval stats.

## v2.16.0

### Substreams Performance (RPC V4, New blocks from last partial)

* **RPC V4 protocol with `BlockScopedDatas` batching**: Multiple `BlockScopedData` messages are now batched into a single `BlockScopedDatas` response, reducing gRPC round-trips and message framing overhead during backfill. Clients automatically fall back V4 → V3 → V2 when connecting to older servers, so no flag changes are required.
* **S2 compression is now the default**: Replaces gzip as the default compression algorithm, providing ~3-5x faster compression/decompression with comparable ratios. The client automatically negotiates compression with the server.
* **VTProtobuf fast serialization**: Both client and server now use [vtprotobuf](https://github.com/planetscale/vtprotobuf) for protobuf marshaling/unmarshaling, providing ~2-3x faster serialization with reduced memory allocations.
* **Server-side message buffering**: Configurable via `--substreams-tier1-output-buffer-size` flag (default: 100 blocks) or `MESSAGE_BUFFER_MAX_DATA_SIZE` environment variable (default: 10MB).
* **Improved Connect/gRPC protocol selection**: Server now efficiently routes requests to the appropriate handler based on content-type, improving performance by ~15% for pure gRPC clients.
* **New blocks from last partial**: "Last partial blocks" are now accepted interchangeably with `new` blocks, allowing faster full blocks for requests that do not ask for partial blocks.

### Added

* Add `firecore tools substreams logs connections <user_id>` command to query Cloud Logging and show Substreams connections for an organization. Correlates incoming requests with stats by trace ID and presents a summary table showing active, closed, and error connections with details like network, source IP, module, duration, and blocks processed.

### Removed

* Remove alpha partial blocks support in firehose service (only exposed via substreams)

## v2.15.9

* Substreams: Improved 'partial blocks': support new pbbstream's "LastPartial" field, fix 'undo' scenarios for stores
* Reduce RAM usage with partial blocks (relayer, substreams, firehose)
* Prevent panic if transactionTrace.receipt is nil in LogFilter (even if it is not a normal scenario)

## v2.15.8

* Fix eth poller issue with marshalling block number (regression in v2.15.5)

## v2.15.7

* Bump Golang to build to 1.25

### Substreams

* Fix issue where a retry on dstore while writing a fullKV would corrupt the file, making it unreadable. Fix prevents this and also now deletes affected files when they are detected
* Fix bug where so request could get stuck forever (until the clients drops or server restarts).
* Fix issue where transient HTTP/2 stream errors (e.g., `INTERNAL_ERROR`) from `dstore` were being treated as fatal errors instead of being retried. These transient network errors are now detected and retried with exponential backoff.

## v2.15.6

### Added

* Added bucketed prometheus metrics `head_block_relative_time_sum` to help investigate latency and pipeline performance:
  - "app=firehose_output" and "app=substreams_output" that shows latency between outputing live blocks and their blocktime.
  - "app=relayer" for latency at relayer's input
* Substreams: Fixed underflow in 'FailedPrecondition desc = request needs to process a total of x blocks' error when running from 'substreams run' with a start-block in the future.
* Bump base64 library to use a much faster one in reader
* dstore: bumped google storage lib to v1.59.1 to fix a bug in their multi-range downloader, in case it affects us

## v2.15.5

### Substreams fixes

* Fix issue where "live backfiller" would not create segments after reconnecting with a cursor starting from a previous quicksave, causing delays in future reconnection
* Prevent "panic" when log messages are too large: instead, they will be truncated with a 'some logs were truncated' message.
* Raise max individual log message size from 128k to 512k
* Raise max log message size for a full block from 128k to 5MiB
* Reduce log level from Warn to Debug when we fail to get or set the store size (for backends that don't support it)

### Substreams Partial blocks (experimental)

* Removed PartialsData message and brought back this data inside the good old BlockScopedData
* added the following fields to BlockScopedData:
  - bool `is_partial` to indicate if this block is a partial block. The following two fields are only present when `is_partial==true`
  - optional bool `is_last_partial` to indicate if this is the last partial of a given block (with correct block hash)
  - optional uint32 `partial_index` to indicate the index of this partial block within the full block
* renamed `partial_blocks_only` flag to `partial_blocks` on substreams Blocks request
* removed `include_partial_blocks` flag from substreams Blocks request

### AWS Store

* Migrated from AWS SDK for Go v1 to v2 (`github.com/aws/aws-sdk-go` → `github.com/aws/aws-sdk-go-v2`)

### Azure store

* Added support for "workload identity credentials" in Azure. Order of preference is:
  - If `AZURE_STORAGE_KEY` is set, use shared key credential (previous behavior)
	- Otherwise, use DefaultAzureCredential which supports:
	  - Managed Identity (for Azure resources)
	  - Service Principal (via AZURE_CLIENT_ID, AZURE_CLIENT_SECRET, AZURE_TENANT_ID)
	  - Azure CLI credentials
	  - Visual Studio Code credentials

### RPC Poller

* Added `requests_hash` (EIP-7685) field handling to the RPC poller.

## v2.14.4

### Partial blocks

Added experimental support for partial blocks (e.g. Flashblocks on Base)

See https://docs.substreams.dev/reference-material/chains-and-endpoints/flashblocks for details about how they work in Substreams.

* `SUBSTREAMS_BIGGEST_PARTIAL_BLOCK_INDEX` environment variable to specify the index to use when bundling the "last partial block" from the full block. (default: 10, for Base)
* Added flag `--include-partial-blocks` on `tools firehose-client`

### Eth calls

* Introduced ETH_CALL_USE_BLOCK_NUMBER_DURATION environment variable. When set, all RPC calls older than that duration will be done targeting the block by number instead of hash.
  The ETH_CALL_FALLBACK_TO_LATEST_DURATION mechanism can still be applied over this, as it has precedence.

### Bugfixes

* Substreams: fixed issue where "live backfiller" would not create segments after reconnecting with a cursor starting from a previous quicksave, causing delays in future reconnection

## v2.14.3

### Substreams

* Fixed substreams regression from v2.14.2 where some jobs would not get scheduled correctly, resulting in failure with the mssage  `get size of store "...": opening file: not found`.
* Introduced ETH_CALL_FALLBACK_TO_LATEST_DURATION environment variable. When set, all RPC calls older than that duration will be done targeting "latest" block instead of current.
  Calls that return error code -32602 (invalid params) will also be retried using the latest block reference instead of the original block hash.
  This is to support chains where "archive nodes" do not exist, allowing serving recent data nonetheless.

## v2.14.2

> [!IMPORTANT]
> This version contains a bug in scheduling of substreams stages which can cause some requests to fail with the message `get size of store "...": opening file: not found`.
> Operators are advised to upgrade to v2.14.3 as soon as possible.

### Substreams

* Fix egress bytes calculation when running in noop or dev mode with specified output debug modules
* Added Foundational store v2 protocol support
* Reduced memory usage when loading large stores
* Added opt-in memory limits related to loading FullKV stores, gated by environment variables:
  - "SUBSTREAMS_STORE_SIZE_LIMIT_PER_REQUEST" (default allows 5GiB: `5368709120`): limit size of all loaded stores for a single request, in bytes. Set to a numeric value in bytes.
  - "SUBSTREAMS_ENFORCE_STORE_SIZE_LIMIT_PER_REQUEST" (default false): if set to `true`, enforce the limit above instead of just logging a warning
  - "SUBSTREAMS_TOTAL_STORE_SIZE_LIMIT_PERCENT" (default: 75): limit the size in-memory of all loaded stores concurrently on the instance, in percentage of usable memory (cgroup or system total -- regardless of free or available)
  - "SUBSTREAMS_ENFORCE_TOTAL_STORE_SIZE_LIMIT" (default: false): if set to `true`, enforce the limit above instead of just logging a warning
* Fixed an edge case where substreams with modules depending on stores that start on the future would fail and incorrectly report an error about "tier2 version being incompatible"

## v2.14.1

### Substreams

* Add store size to substreams starts
* Add store and foundational-store list to incoming request stats
* Fix a panic (nil pointer) when skipping blocks via indexes on stores on tier2

## v2.14.0

### Substreams v1.17.0

#### New sf.substreams.rpc.v3.Stream/Blocks endpoint added

* This new endpoint removes the need for complex "mangling" of the package on the client side.
* Instead of expecting `sf.substreams.v1.Modules` (with the client having to apply parameters, network, etc.), the `sf.substreams.rpc.v3.Request` now expects:
  - a `sf.substreams.v1.Package`.
  - a `map<string, string>` of `params`
  - the `network` string
  which will all be applied to the package server-side.
* It returns the same object as the v2 endpoint, i.e. a stream of `sf.substreams.rpc.v2.Response`
* It is added on top of the existing 'v2' endpoint, both being active at the same time.
* To enable it, operators will simply need to ensure that their routing allows the `/sf.substreams.rpc.v3.Stream/*` path.
* Cached spkg on the server will now contain protobuf definitions, simplifying debugging of user requests.
* Emitted metrics for requests can now be `sf.substreams.rpc.v3/Blocks` instead of always `sf.substreams.rpc.v2/Blocks`, make sure that your metering endpoint can support it.

Note: recent substreams clients will support both endpoints, first trying the v3 and automatically falling back to v2 if they hit a "404 Not Found" or "Not Implemented" error.

#### Bug fixes

* Fixed a bug with BlockFilter: a skipped module would send BlockScopedData (in dev or near HEAD, to follow progress) with an empty module name, breaking some sinks. Module name was present if requesting a module dependent on that skipped module. Now the module name is always included.

## v2.13.3

* Bumped to [firehose-core v1.11.3](https://github.com/streamingfast/firehose-core/releases/tag/v1.11.3)
  * Improved panic message when reader node encounter a block whose finality is bigger than the block itself to include `lib_num`, `block_num`, `distance`, and `max_distance` for easier debugging.

  * Updated `firehose-networks` dependency to `v0.2.2` (latest).

  * Fixed `common-one-block-store-url` flag not expanding environment variables in all apps.

## v2.13.2

### Substreams v1.16.6

* Updated Wasmtime runtime from v30.0.0 to v36.0.0, bringing performance improvements, inlining support, Component Model async implementation, and enhanced security features.
* Added WASM bindgen shims support for Wasmtime runtime to handle WASM modules with WASM bindgen imports (when Substreams Module binary is defined as type `wasm/rust-v1+wasm-bindgen-shims`).
* Added support for foundational-store (in wasmtime and wazero).
* Added foundational-store grpc client to substreams engine.
* Fixed module caching to properly handle modules with different runtime extensions.

## v2.13.1

### Substreams

#### Metering

* 'paymentgateway' metering plugin renamed to `tgm`,  now supports the `indexer-api-key` parameter.

#### Session (stream + workers management)

* Concurrent streams and workers limits are now handled under the new session plugin, available under `common-session-plugin` argument.

* The following flags were removed, now handled by that session plugin
  - `substreams-tier1-global-worker-pool-address`
  - `substreams-tier1-global-request-pool-address`
  - `substreams-tier1-global-worker-pool-keep-alive-delay`
  - `substreams-tier1-global-request-pool-keep-alive-delay`
  - `substreams-tier1-default-max-request-per-use`
  - `substreams-tier1-default-minimal-request-life-time-second`

* To use thegraph.market as a session plugin, use:
  `--common-session-plugin=tgm://session.thegraph.market:443?indexer-api-key={your-api-key}` (requires specific indexer API key)
  see https://github.com/streamingfast/tgm-gateway/tree/develop/session for details on the various flags

* To use simple local session management, use:
  `--common-session-plugin=local://?max_sessions=30&max_sessions_per_user=3&max_workers_per_user=10&max_workers_per_session=10`
  see https://github.com/streamingfast/dsession/tree/main/local for details on those flags

* Note: The 'max_sessions' parameter from the `common-session-plugin` is now also used to limit the number of firehose streams.

* If you were using a custom GRPC implementation for `--substreams-tier1-global-worker-pool-address` and `--substreams-tier1-global-request-pool-address` (ex: localhost:9010),
  simply use this value for the session plugin: `--common-session-plugin=tgm://localhost:9010?plaintext=true`, it is compatible.

#### Stability

* Fix a slow memory leak around metering plugin on tier2
* Add a maximum execution time for a full tier2 segment. By default, this is 60 minutes. It will fail with `rpc error: code = DeadlineExceeded desc = request active for too long`.
  It can be configured from the --substreams-tier2-segment-execution-timeout flag
* Fix `subscription channel at max capacity` error: when the LIVE channel is full (ex: slow module execution or slow client reader), the request will be continued from merged files instead of failing, and gracefully recover if performance is restored.
* Improve log message for 'request active for a long time', adding stats.

## v2.13.0

### Substreams (v1.16.4)

#### Tier1 thread / memory leak

* Fix thread leak on filereader (tier1)

#### Authentication changes

People using their own authentication layer will need to consider these changes before upgrading!

* Renamed config headers that come from authentication layer:
  - `x-sf-user-id` renamed to `x-user-id` (from dauth module)
  - `x-sf-api-key-id` renamed to `x-api-key-id` (from dauth module)
  - `x-sf-meta` renamed to `x-meta` (from dauth module)
  - `x-sf-substreams-parallel-jobs` renamed to `x-substreams-parallel-workers`
* Allow decreasing `x-substreams-parallel-workers` through an HTTP headers (auth layer determines higher bound)
* Detect value for the 'stage layer parallel executor max count' based on the `x-plan-tier` header (removed `x-sf-substreams-stage-layer-parallel-executor-max-count` handling)

#### New authentication plugin

* Added `tgm://auth.thegraph.market?indexer-api-key=<API_KEY>&reissue-jwt-max-age-secs=600` plugin that allows an indexer to use The Graph Market as the authentication source.
  An API key with special "indexer" feature is needed to allow repeated calls to the API without rate limiting (for Key-based authentication and reissuance of "untrusted long-lived JWTs").

## v2.12.4

### Substreams (v1.16.2)

* **Added** mechanism to immediately cancel pending requests that are doing an 'external call' (ex: eth_call) on a given block when it gets forked out (UNDO because of a reorg).
* **Fixed** handling of invalid module kind: prevent heavy logging from recovered panic
* Error considered deterministic which will cache the error forever are now suffixed with `<original message> (deterministic error)`.

## v2.12.3

(removed release with wrong substreams version)

## v2.12.2

### Substreams

* fix: eth_calls returning rpc error code -32003 (InvalidFEOpcode) will not retry forever

## v2.12.1

### Substreams

* [OPERATORS] Tier2 servers must be upgraded BEFORE tier1 servers
* tier2 servers will now stream outputs for the 'first segment', to speed up time to first block
* Return 'processed blocks' counter to client at the end of the request
* Progress notifications will only be sent every 500ms for the first minute, then reduce rate up to every 5 seconds (can be overridden per request)
* Added `dev_output_modules` to protobuf request (if present, in dev mode, only send the output of the modules listed)
* Added `progress_messages_interval_ms` to protobuf request (if present, overrides the rate of progress messages to that many milliseconds)

## v2.12.0

[Broken release, do not use]

## v2.11.13

* This release is a hotfix for a thread leak in substreams leading to a slow memory leak.

## v2.11.12

### Substreams improvements v1.15.8

Rework the execout File read/write to improve memory efficiency:

* This reduces the RAM usage necessary to read and stream data to the user on tier1,
  as well as to read the existing execouts on tier2 jobs (in multi-stage scenario)

* The cached execouts need to be rewritten to take advantage of this, since their data is currently not ordered:
  the system will automatically load and rewrite existing execout when they are used.

* Code changes include:
  - new FileReader / FileWriter that "read as you go" or "write as you go"
  - No more 'KV' map attached to the File
  - Split the IndexWriter away from its dependencies on execoutMappers.
  - Clock distributor now also reads "as you go", using a small "one-block-cache"

* Removed `SUBSTREAMS_OUTPUT_SIZE_LIMIT_PER_SEGMENT` env var (since this is not a RAM issue anymore)
* Add `uncompressed_egress_bytes` field to `substreams request stats` log message

### Poller

* add `--headers` flag to `fireeth tools poller` to allow auhenticated calls to ETH_RPC providers
* add `--allow-empty-receipts-on-block-0` bool flag to work with tron-evm-mainnet
* add `--parallel-workers` int flag to allow increasing from the default (which is now 20 instead of 10)

### Various

* (dstore) Add storageClass query parameter for s3:// urls on stores (@fschoell)
* Update the firehose-beacon proto to include the new Electra spec in the 'well-known' protobuf definitions (@fschoell)
* Use The Graph's Network Registry to recognize chains by genesis blocks and fill the 'advertise' server on substreams/firehose

## v2.11.11

### Substreams improvements v1.15.7

* Tier2 jobs now write mapper outputs "as they progress", preventing memory usage spikes when saving them to disk.
* Tier2 jobs now limit writing and loading mapper output files to a maximum size of 8GiB by default.
* Added`SUBSTREAMS_OUTPUT_SIZE_LIMIT_PER_SEGMENT` (int) environment variable to control this new limit.
* Added `SUBSTREAMS_STORE_SIZE_LIMIT` (uint64) env var to allow overwriting the default 1GiB value
* Added `SUBSTREAMS_PRINT_STACK` (bool) env var to enable printing full stack traces when caught panic occurs
* Added `SUBSTREAMS_DEBUG_API_ADDR` (string) environment variable to expose a "debug API" HTTP interface that allows blocking connections, running GC, listing or canceling active requests.
* Prevent a deterministic failure on a module definition (mode, valueType, updatePolicy) from persisting when the issue is fixed in the substreams.yaml https://github.com/streamingfast/substreams/issues/621
* Metering events on tier2 now bundled at the end of the job (prevents sending metering events for failing jobs)
* Added metering for: "processed_blocks" (block * number of stages where execution happened) and "egress_bytes"

## v2.11.10

* Substreams: properly classify eth_calls errors as deterministic on erigon (`return data out of bounds` and `Reverted 0x.....`)
* Substreams: Speed up DeleteByPrefix operations (5x perf improvement on some heavy substreams)
* Substreams: Release existingExecOuts memory as blocks progress on tier2 job

## v2.11.9

### Block

* Added missing `address` in `SetCodeAuthorization` structure for proper recording of EIP-7702 feature, this arrives in time for Mainnet but Holesky, Sepolia, BSC Chapel, BSC Mainnet and Arbitrum Sepolia will need to be backfilled to fix the issue at a later time.

## v2.11.8

### Substreams performance improvements v1.15.4

* (RAM+CPU) dedupe execution of modules with same hash but different name when computing dependency graph. (#619)
* (RAM) prevent memory usage burst on tier2 when writing mapper by streaming protobuf items to writer
* Tier1 requests will no longer error out with "service currently overloaded" because tier2 servers are ramping up

### New 'firehose' reader

* Add `reader-node-firehose` which creates one-blocks by consuming blocks from an already existing Firehose endpoint. This can be used to set up an indexer stack without having to run an instrumented blockchain node, or getting redundancy from another firehose provider.

### Other

* Bumped grpc-go lib to 1.72.0
* Now building `amd64` and `arm64` Docker images on push & release.

## v2.11.7
* Added support to Balance Change REASON_REVERT for needed by optimism.

## v2.11.6

* Better documentation on versions of `Block` and known issues on version 3.

## v2.11.5

* Bump substreams to v1.15.2
* fix the 'quicksave' feature on substreams (incorrect block hash on quicksave)

## v2.11.4

### Substreams (v1.15.1)

* Save deterministic failures in WASM in the module cache (under a file named `errors.0123456789.zst` at the failed block number), so further requests depending on this module at the same block can return the error immediately without re-executing the module.

* Fix `module_wasm_ext_duration` value in 'substreams request stats' log (always 0 since using wasmtime)

## v2.11.3

### Substreams

* Fix a panic when a module times out on tier2 while being executed from cached outputs
* eth_call timeout logs now properly show 0x-prefixed values
* Add environment variables to control retry behavior, "SUBSTREAMS_WORKER_MAX_RETRIES" (default 10) and "SUBSTREAMS_WORKER_MAX_TIMEOUT_RETRIES" (default 2), changing from previous defaults (720 and 3)
  The worker_max_timeout_retries is the number of retries specifically applied to block execution timing out (ex: because of external calls)
* The mechanism to slow down processing segments "ahead of blocks being sent to user" has been disabled on "noop-mode" requests, since these requests are used to pre-cache data and should not be slowed down.
* The "number of segments ahead" in this mechanism has been increased from `>number of parallel workers>` to `<number of parallel workers> * 1.5`
* Tier2 now returns GRPC error codes for `DeadlineExceeded` when it times out, and `ResourceExhausted` when a request is rejected due to overload
* Tier1 now correctly reports tier2 job outcomes in the `substreams request stats`
* Added jitter in "retry" logic to prevent all workers from retrying at the same time when tier2 are overloaded

## v2.11.2

### Substreams (v1.14.3)

#### Bugfixes

* Added RPC code `-32600` as a deterministic error, happen if the JSON-RPC request itself is malformed.

* Fixed `runtime error: slice bounds out of range` error on heavy memory usage with wasmtime engin

* Added a validation on a module for the existence of 'triggering' inputs: the server will now fail with a clear error message
  when the only available inputs are stores used with mode 'get' (not 'deltas'), instead of silenlty skipping the module on every block.

* Fixed a bug where the tier1 would not catch tier2 'module execution timeout' error, improved error messages related to timeouts during eth_call

#### Performance

* Added a mechanism for 'production-mode' requests where the tier1 will not schedule tier2 jobs over { max_parallel_subrequests } segments above the current block being streamed to the user.
  This will ensure that a user slowly reading blocks 1, 2, 3... will not trigger a flood of tier2 jobs for higher blocks, let's say 300_000_000, that might never get read.

#### Service lifecycle

* Improved connection draining on shutdown: Now waits for the end of the 'shutdown-delay' before draining and refusing new connections, then waits for 'quicksaves' and successful signaling of clients, up to a max of 30 sec.

#### Logging / errors

* Added information about the number of blocks that need to be processed for a given request in the `sf.substreams.rpc.v2.SessionInit` message
* Added an optional field `limit_processed_blocks` to the `sf.substreams.rpc.v2.Request`. When set to a non-zero value, the server will reject a request that would process more blocks than the given value with the `FailedPrecondition` GRPC error code.
* Improved error messages when a module execution is timing out on a block (ex: due to a slow external call) and now return a `DeadlineExceeded` Connect/GRPC error code instead of a Internal. Removed 'panic' from wording.
* In 'substreams request stats' log, add fields: `remote_jobs_completed`, `remote_blocks_processed` and `total_uncompressed_read_bytes`

## v2.11.1

### Substreams (v1.14.1)

* Fix another `cannot resolve 'old cursor' from files in passthrough mode -- not implemented` bug when receiving a request in production-mode with a cursor that is below the "linear handoff" block

## v2.11.0

### Substreams (v1.14.0)

#### Reconnection time

* Implement "QuickSave" feature to save the state of "live running" substreams stores when shutting down, and then resume processing from that point if the cursor matches.
  - Added flag `substreams-tier1-quicksave-store` to enable quicksave when non-empty
    (requires `--common-system-shutdown-signal-delay` to be set to a long enough value to save the in-flight stores)

#### Performance

* Rust modules will now be executed with `wasmtime` by default instead of `wazero`.
  - Prevents the whole server from stalling in certain memory-intensive operations in wazero.
  - Speed improvement: cuts the execution time in half in some circumstances.
  - Wazero is still used for modules with `wbindgen` and modules compiled with `tinygo`.
  - Set env var `SUBSTREAMS_WASM_RUNTIME=wazero` to revert to previous behavior.

## v2.10.0

### Block Model

The Ethereum block model has been updated to account for upcoming Prague fork. Namely, we added support for the new `SetCode` transaction's
type, added extracted `SetCodeAuthorization` elements from the transaction and added new gas changes that were introduced in the hard fork.

Also, `totalDifficulty` field is now deprecated, it has been removed entirely from `geth` codebase which means future reprocessing of
data wouldn't be able to populated that field anymore. If you used that field somehow, you should stop using it. At some point
we will remove the field entirely.

Also, from Prague hard-fork and onward, the Block model will now switch to version 4 of the block model (a.k.a Firehose Ethereum Block 3.0).
This means that for a given network, `block.number < Prague`, block will be using version 3 (a.k.a Firehose Ethereum Block 2.3) and when
`block.number >= Prague`, it will be version 4. This is deterministic per network as the Prague block is deterministic.

This does **not** change at the structure of the various element, everything stays the same in that aspect so the version 4 model is
backward compatible. What the new version changes:
 - Does not populate `accountCreations` field anymore, this was bogus from day 1 and should never be used.
 - Fix `executedCode` field to be more accurate now, as soon as one opcode is executed, this will be set now and not otherwise.
 - The root's call `BeginOrdinal` is now fixed and not always 0.
 - Ordinals in presence of system calls are now correctly ordered.
 - The `returnData` is now properly populated.
 - The `keccakPreimage` data being "." is now fixed.
 - The call's `input` field is now properly populated on contract creation, it was omitted before.
 - There is new gas changed behind recorded now mainly for full view of how gas is allocated, consumed and returned.

### Reader Node

For upcoming Prague hard forks (BNB, Holesky, Sepolia, Mainnet), you will start using `geth` Firehose 3.0 version, so our Firehose enabled
releases suffixed with `-fh3.0`.

This new Firehose 3.0 `geth` tracer is built on the new `geth` Core Tracing API introduced in Geth 1.14. This new version changes how
one must start the `geth` binary.

So for Holesky hard-fork, you will need to use https://github.com/streamingfast/go-ethereum/releases/tag/geth-v1.15.2-fh3.0, here what
you need when you will update your `reader-node`'s `reader-node-arguments` field:

- Remove `--firehose-enabled` and any flag starting with `--firehose-...`.
- Add `--vmtrace=firehose` flag which activates Firehose output (**Important** do not miss this change, otherwise you will not process new blocks, will make it the default soon).
- Add `--syncmode=full` flag which is not set automatically anymore.

### Substreams v1.13.0

#### Capacity Management

* Integrated the `GlobalRequestPool` service in the `Tier1App` to manage global requests pooling.
* Integrated the `GlobalWorkerPool` service in the `Tier1App` to manage global worker pooling.

* Added flag `substreams-tier1-global-worker-pool-address`, the address of the global worker pool to use for the substreams tier1. (disabled if empty).
* Added flag `substreams-tier1-global-worker-pool-keep-alive-delay` delay between two keep alive call to the global worker pool (default is 25s").
* Added flag `substreams-tier1-global-request-pool-keep-alive-delay` delay between two keep alive call to the global worker pool for request (default is 25s).
* Added flag `substreams-tier1-default-max-request-per-user` default max request per user, this will be use of the global worker pool is not reachable (default is 5).
* Added flag `substreams-tier1-default-minimal-request-life-time-second` default minimal request life time, this will be use of the global worker pool is not reachable (default is 180).

* Limit parallel execution of a stage's layer: Previously, the engine was executing modules in a stage's layer all in parallel.
  We now change that behavior, development mode will from now on execute every sequentially and when in production mode will
  limit parallelism to 2 (hard-coded) for now.
  The auth plugin can control that value dynamically by providing a trusted header `X-Sf-Substreams-Stage-Layer-Parallel-Executor-Max-Count`.

#### Performance

* Fixed a regression since "v1.7.3" where the SkipEmptyOutput instruction was ignored in substreams mappers
* Add shared cache for tier1 execution near HEAD, to prevent multiple tier1 instances from reprocessing the same module on the same block when it comes in (ex: foundational modules)
* Improved fetching of state caches on tier1 requests to speed up "time to first data"

### Tools

* make 'compare-blocks' command support one-blocks stores as well as merged-blocks

## v2.9.4

- Bump `substreams` lib to `v1.12.3`
  - Improved logging of requests beginning/end
  - Improved `noop` mode (now sends less data)

## v2.9.3

* Fixed `fireeth tools geth enforce-peers --once` shorthand flag registration now collapsing with `fireeth tools -o (for --output)`.

  This means the `fireeth tools geth enforce-peers` command does **not** accept `-o` anymore for once and if you were using it, replace with `--once`.

## v2.9.2

* Fixed `substreams-tier2` not setting itself ready correctly on startup since `v2.9.0`.

* Added support for `--output=bytes` mode which prints the chain's specific Protobuf block as bytes, the encoding for the bytes string printed is determined by `--bytes-encoding`, uses `hex` by default.

* Added back `-o` as shorthand for `--output` in `firecore tools ...` sub-commands.

## v2.9.1

* Add back `grpc.health.v1.Health` service to `firehose` and `substreams-tier1` services (regression in 2.9.0)
* Give precedence to the tracing header `X-Cloud-Trace-Context` over `Traceparent` to prevent user systems' trace IDs from leaking passed a GCP load-balancer

## v2.9.0

### Reader

* Reader Node Manager HTTP API now accepts `POST http://localhost:10011/v1/restart<?sync=true>` to restart the underlying reader node binary sub-process. This is a alias for `/v1/reload`.

### Tools

* Enhanced `fireeth tools print merged-blocks` with various small quality of life improvements:
  - Now accepts a block range instead of a single start block.
  - Passing a single block as the block range will print this single block alone.
  - Block range is now optional, defaulting to run until there is no more files to read.
  - It's possible to pass a merged blocks file directly, with or without an optional range.

### Firehose

> [!IMPORTANT]
> This release will reject firehose connections from clients that don't support GZIP or ZSTD compression. Use `--firehose-enforce-compression=false` to keep previous behavior, then check the logs for `incoming Substreams Blocks request` logs with the value `compressed: false` to track users who are not using compressed HTTP connections.

> [!IMPORTANT]
> This release removes the old `sf.firehose.v1` protocol (replaced by `sf.firehose.v2` in 2022, this should not affect any reasonably recent client).

* Add support for ConnectWeb firehose requests.
* Always use gzip compression on firehose requests for clients that support it (instead of always answering with the same compression as the request).

### Substreams

* The `substreams-tier1` app now has two new configuration flags named respectively `substreams-tier1-active-requests-soft-limit` and `substreams-tier1-active-requests-hard-limit`
helping better load balance active requests across a pool of `tier1` instances.

  The `substreams-tier1-active-requests-soft-limit` limits the number of client active requests that a tier1 accepts before starting
  to be report itself as 'unready' within the health check endpoint. A limit of 0 or less means no limit.

  This is useful to load balance active requests more easily across a pool of tier1 instance. When the instance reaches the soft
        limit, it will start to be unready from the load balancer standpoint. The load balancer in return will remove it from the list
        of available instances, and new connections will be routed to remaining clients, spreading the load.

        The `substreams-tier1-active-requests-hard-limit` limits the number of client active requests that a tier1 accepts before
  rejecting incoming gRPC requests with 'Unavailable' code and setting itself as unready. A limit of 0 or less means no limit.

  This is useful to prevent the tier1 from being overwhelmed by too many requests, most client auto-reconnects on 'Unavailable' code
  so they should end up on another tier1 instance, assuming you have proper auto-scaling of the number of instances available.

* The `substreams-tier1` app now exposes a new Prometheus metric `substreams_tier1_rejected_request_counter` that tracks rejected
  requests. The counter is labelled by the gRPC/ConnectRPC returned code (`ok` and `canceled` are not considered rejected requests).

* The `substreams-tier2` app now exposes a new Prometheus metric `substreams_tier2_rejected_request_counter` that tracks rejected
  requests. The counter is labelled by the gRPC/ConnectRPC returned code (`ok` and `canceled` are not considered rejected requests).

* Properly accept and compress responses with `gzip` for browser HTTP clients using ConnectWeb with `Accept-Encoding` header
* Allow setting subscription channel max capacity via `SOURCE_CHAN_SIZE` env var (default: 100)

## v2.8.4

### Substreams

* Fix an issue preventing proper detection of gzip compression when multiple headers are set (ex: python grpc client)
* Fix an issue preventing some tier2 requests on last-stage from correctly generating stores. This could lead to some missing "backfilling" jobs and slower time to first block on reconnection.
* Fix a thread leak on cursor resolution resulting in bad counter for active connections
* Add support for zstd encoding on server

## v2.8.3

> [!NOTE]
> This release will reject connections from clients that don't support GZIP compression. Use `--substreams-tier1-enforce-compression=false` to keep previous behavior, then check the logs for `incoming Substreams Blocks request` logs with the value `compressed: false` to track users who are not using compressed HTTP connections.

* Fix broken `tools poller` command in v2.8.2

## v2.8.2

> [!WARNING]
> Do NOT use this version with `tools poller`, a flag issue prevents the poller from starting up. Recommended that you upgrade to v2.8.3 ASAP

> [!NOTE]
> This release will reject connections from clients that don't support GZIP compression. Use `--substreams-tier1-enforce-compression=false` to keep previous behavior, then check the logs for `incoming Substreams Blocks request` logs with the value `compressed: false` to track users who are not using compressed HTTP connections.

* Bump firehose-core to [v1.6.8](https://github.com/streamingfast/firehose-core/releases/tag/v1.6.8)
* Substreams: add `--substreams-tier1-enforce-compression` to reject connections from clients that do not support GZIP compression
* Substreams performance: reduced the number of mallocs (patching some third-party libraries)
* Substreams performance: removed heavy tracing (that wasn't exposed to the client)
* Fixed `--reader-node-line-buffer-size` flag that was not being respected in reader-node-stdin app
* poller: add `--max-block-fetch-duration`

## v2.8.1

* `firehose-grpc-listen-addr` and `substreams-tier1-grpc-listen-addr` flags now accepts comma-separated addresses (allows listening as plaintext and snakeoil-ssl at the same time or on specific ip addresses)
* rpc-poller: fix fetching the first block on an endpoint (was not following the cursor, failing unnecessarily on non-archive nodes)

## v2.8.0

* Adding `requests_hash` which was added by EIP-7685
* Adding nil safety check on the `CombinedFilter` and looping over the transaction_trace receipts
* Bump `substreams` and `dmetering` to latest version adding the `outputModuleHash` to metering sender.

## v2.7.5

### Substreams fixes

> **Note** All caches for stores using the updatePolicy `set_sum` (added in substreams v1.7.0) and modules that depend on them will need to be deleted, since they may contain bad data.

* Fix bad data in stores using `set_sum` policy: squashing of store segments incorrectly "summed" some values that should have been "set" if the last event for a key on this segment was a "sum"
* Fix small bug making some requests in development-mode slow to start (when starting close to the module initialBlock with a store that doesn't start on a boundary)

## v2.7.4

### Substreams fixes

* Fixed an(other) issue where multiple stores running on the same stage with different initialBlocks will fail to proress (and hang)

## v2.7.3

### Substreams fixes

* Fix bug where some invalid cursors may be sent (with 'LIB' being above the block being sent) and add safeguard/loggin if the bug appears again
* Fix panic in the whole tier2 process when stores go above the size limit while being read from "kvops" cached changes
* Fix "cannot resolve 'old cursor' from files in passthrough mode" error on some requests with an old cursor
* Fix handling of 'special case' substreams module with only "params" as its input: should not skip this execution (used in graph-node for head tracking)
  -> empty files in module cache with hash `d3b1920483180cbcd2fd10abcabbee431146f4c8` should be deleted for consistency

## v2.7.2

### Core

* [Operator] The flag `--advertise-block-id-encoding` now accepts shorter form: `hex`, `base64`, etc. The older longer form `BLOCK_ID_ENCODING_HEX` is still supported but we suggested using the shorter form from now on.

### Substreams v1.10.2

> **Note** Since a bug that affected substreams with "skipping blocks" was corrected in this release, any previously produced substreams cache should be considered as possibly corrupted and be eventually replaced

* Substreams: fix bad handling of modules with multiple inputs when only one of them is filtered, resulting in bad outputs in production-mode.
* Substreams: fix stalling on some substreams with stores and mappers with different start block numbers on the same stage
* Substreams: fix 'development mode' and LIVE mode executing some modules that should be skipped

## v2.7.1

* Bump substreams to v1.10.0
* Bump firehose-core to v1.6.1

## v2.7.0

* Add `sf.firehose.v2.EndpointInfo/Info` service on Firehose and `sf.substreams.rpc.v2.EndpointInfo/Info` to Substreams endpoints. This involves the following new flags:
  * `advertise-chain-name` Canonical name of the chain according to <https://thegraph.com/docs/en/developing/supported-networks/> (required, unless it is in the "well-known" list)
  * `advertise-chain-aliases` Alternate names for that chain (optional)
  * `advertise-block-features` List of features describing the blocks (optional)
  * `ignore-advertise-validation` Runtime checks of chain name/features/encoding against the genesis block will no longer cause server to wait or fail.

* Add a well-known list of chains (hard-coded in `wellknown/chains.go` to help automatically determine the 'advertise' flag values). Users are encouraged to propose Pull Requests to add more chains to the list.
* The new info endpoint adds a mandatory fetching of the first streamable block on startup, with a failure if no block can be fetched after 3 minutes and you are running `firehose` or `substreams-tier1` service.
  It validates the following on a well-known chain:
  * if the first-streamable-block Num/ID match the genesis block of a known chain, e.g. `matic`, it will refuse another value for `advertise-chain-name` than `matic` or one of its aliases (`polygon`)
  * If the first-streamable-block does not match any known chain, it will require the `advertise-chain-name` to be non-empty

* Substreams: add `--common-tmp-dir` flag to activate local caching of pre-compiled WASM modules through wazero v1.8.0 feature (performance improvement on WASM compilation)
* Substreams: revert module hash calculation from `v2.6.5`, when using a non-zero firstStreamableBlock. Hashes will now be the same even if the chain's first streamable block affects the initialBlock of a module.
* Substreams: add `--substreams-block-execution-timeout` flag (default 3 minutes) to prevent requests stalling. Timeout errors are returned to the client who can decide to retry.

## v2.6.7

* Bump substreams to v1.9.3: fix high CPU usage on tier1 caused by a bad error handling

## v2.6.6

* Bump substreams to v1.9.2: Prevent Noop handler from sending outputs with 'Stalled' step in cursor (which breaks substreams-sink-kv)
* Bump firehose-core to v1.5.6: add `--reader-node-line-buffer-size` flag and bump default value from 100M to 200M to go over crazy block 278208000 on Solana

## v2.6.5

### Fixed

* Fixed a bug in the blockfetcher which could cause transactions receipts to be nil
* Fixed a bug in substreams where chains with non-zero first-streamable-block would cause some substreams to hang. Solution changes the 'cached' hashes for those substreams.

## v2.6.4

### Substreams bumped to v1.9.0

#### Important Substreams BUG FIX

* Fix a bug introduced in v1.6.0 that could result in corrupted store "state" file if all
  the "outputs" were already cached for a module in a given segment (rare occurence)
* We recommend clearing your substreams cache after this upgrade and re-processing or
  validating your data if you use stores.

#### Added

* Expose a new intrinsic to modules: `skip_empty_output`, which causes the module output to be skipped if it has zero bytes. (Watch out, a protobuf object with all its default values will have zero bytes)
* Improve schedule order (faster time to first block) for substreams with multiple stages when starting mid-chain

## v2.6.3

* fix "hub" not recovering on certain disconnections in relayer/firehose/substreams (scenarios requiring full restart)

## v2.6.2

* Bumped firehose-core to v1.5.2 and substreams v1.8.0

### Substreams changes

* Added substreams back-filler to populate cache for live requests when the blocks become final
* Fixed: truncate very long details on error messages to prevent them from disappearing when behind a (misbehaving) load-balancer

## v2.6.1

### Improvements

* Bumped firehose-core v1.5.1 and substreams v1.7.3

* Bootstrapping from live blocks improved for chains with very slow blocks or with very fast blocks (affects relayer, firehose and substreams tier1)
* Substreams fixed slow response close to HEAD in production-mode

## v2.6.0

### Highlights

* Substreams engine is now able run Rust code that depends on `solana_program` in Solana land to decode and `alloy/ether-rs` in Ethereum land

#### How to use `solana_program` or `alloy`/`ether-rs`

Those libraries when used in a `wasm32-unknown-unknown` context creates in a bunch of [wasmbindgen](https://rustwasm.github.io/wasm-bindgen/) imports in the resulting Substreams Rust code, imports that led to runtime errors because Substreams engine didn't know about those special imports until today.

The Substreams engine is now able to "shims" those `wasmbindgen` imports enabling you to run code that depends libraries like `solana_program` and `alloy/ether-rs` which are known to pull those `wasmbindgen` imports. This is going to work as long as you do not actually call those special imports. Normal usage of those libraries don't accidentally call those methods normally. If they are called, the WASM module will fail at runtime and stall the Substreams module from going forward.

To enable this feature, you need to explicitly opt-in by appending a `+wasm-bindgen-shims` at the end of the binary's type in your Substreams manifest:

```yaml
binaries:
  default:
    type: wasm/rust-v1
    file: <some_file>
```

to become

```yaml
binaries:
  default:
    type: wasm/rust-v1+wasm-bindgen-shims
    file: <some_file>
```

### Others

* Substreams clients now enable gzip compression over the network (already supported by servers).

* Substreams binary type can now be optionally composed of runtime extensions by appending a `+<extension>,[<extesions...>]` at the end of the binary type. Extensions are `key[=value]` that are runtime specifics.

  > [!NOTE]
  > If you were a library author and parsing generic Substreams manifest(s), you will now need to handle that possibility in the binary type. If you were reading the field without any processing, you don't have to change nothing.

## v2.5.3

* bump firehose-core to v1.4.2

## v2.5.2

### Substreams bumped to v1.6.2

* execout: preload only one file instead of two, log if undeleted caches found
* execout: add environment variable SUBSTREAMS_DISABLE_PRELOAD_EXEC_FILES to disable file preloading

## v2.5.1

### Substreams bumped to v1.6.1

* Revert sanity check to support the special case of a substreams with only 'params' as input. This allows a chain-agnostic event to be sent, along with the clock.
* Fix error handling when resolved start-block == stop-block and stop-block is defined as non-zero

## v2.5.0

### Substreams bumped to v1.6.0

> **Note** Upgrading will require changing the tier1 and tier2 versions concurrently, as the internal protocol has changed.

* *Index Modules* and *Block Filter* now supported. See <https://github.com/streamingfast/substreams-foundational-modules> for an example implementation
* Various scheduling and performance improvements
* env variable `SUBSTREAMS_WORKERS_RAMPUP_TIME` changed from `4s` to `0`. Set it to `4s` to keep previous behavior
* `otelcol://` tracing protocol no longer supported

## v2.4.9

### Substreams

* Fixed a crash when `eth_call` batch is of length 0 and a retry is attempted.

* Allow stores to write to stores with out-of-order ordinals (they will be reordered at the end of the module execution for each block)

* Fix issue in substreams-tier2 causing some files to be written to the wrong place sometimes under load, resulting in some hanging requests

## v2.4.8

* The `fireeth tools download-from-firehose` now respects its documentation when doing `--help`, correct invocation now is `fireeth tools download-from-firehose <endpoint> <start>:<end> <output_folder>`.

* The `fireeth tools download-from-firehose` has been improved to work with new Firehose `sf.firehose.v2.BlockMetadata` field, if the server sends this new field, the tool is going to work on any chain. If the server's you are reaching is not recent enough, the tool fallbacks to the previous logic. All StreamingFast endpoints should serves be compatible.

* Firehose response (both single block and stream) now include the `sf.firehose.v2.BlockMetadata` field. This new field contains the chain agnostic fields we hold about any block of any chain.

## v2.4.7

### Substreams fixes

* bump substreams to v1.5.5 with fix in wazero to prevent process freezing on certain substreams

## v2.4.6

* Added support for Firehose reader format 2.5 which will be required for `BSC 1.4.5+`.

## v2.4.5

* Updated block model to add `BalanceChange#Reason.REWARD_BLOB_FEE` for BSC Tycho hard-fork.

## v2.4.4

### Substreams fixes

* fix a possible panic() when an request is interrupted during the file loading phase of a squashing operation.
* fix a rare possibility of stalling if only some fullkv stores caches were deleted, but further segments were still present.
* fix stats counters for store operations time

## v2.4.3

### substreams

* fix memory leak on substreams execution (by bumping wazero dependency)
* remove the need for substreams-tier1 blocktype auto-detection
* fix missing error handling when writing output data to files. This could result in tier1 request just "hanging" waiting for the file never produced by tier2.
* fix handling of dstore error in tier1 'execout walker' causing stalling issues on S3 or on unexpected storage errors
* increase number of retries on storage when writing states or execouts (5 -> 10)
* prevent slow squashing when loading each segment from full KV store (can happen when a stage contains multiple stores)

## v2.4.2

### substreams

* Fix a context leak causing tier1 responses to slow down progressively

## v2.4.1

### Substreams

* fix thread leak in metering affecting substreams
* revert a substreams scheduler optimisation that causes slow restarts when close to head
* add substreams_tier2_active_requests and substreams_tier2_request_counter prometheus metrics

## v2.4.0

### Substreams

* Substreams bumped to @v1.5.0: See <https://github.com/streamingfast/substreams/releases/tag/v1.5.0> for details.

#### Chain-agnostic tier2

* A single substreams-tier2 instance can now serve requests for multiple chains or networks. All network-specific parameters are now passed from Tier1 to Tier2 in the internal ProcessRange request.
* This allows you to better use your computing resources by pooling all the networks together.

> [!IMPORTANT]
> Since the `tier2` services will now get the network information from the `tier1` request, you must make sure that the file paths and network addresses will be the same for both tiers.
> ex: if `--common-merged-blocks-store-url=/data/merged` is set on tier1, make sure the merged blocks are also available from tier2 under the path `/data/merged`.
> The flags `--substreams-state-store-url`, `--substreams-state-store-default-tag`,  `--common-merged-blocks-store-url`, `--substreams-rpc-endpoints stringArray` and `--substreams-rpc-gas-limit` are now ignored on tier2.
> The flag `--common-first-streamable-block` should be set to 0 to accommodate every chain.
> Non-ethereum chains can query a `firehose-ethereum` tier2, but the opposite is not true, since only the `firehose-ethereum` implements the `eth_call` WASM extension.

> [!TIP]
> The cached 'partial' files no longer contain the "trace ID" in their filename, preventing accumulation of "unsquashed" partial store files. The system will delete files under '{modulehash}/state' named in this format`{blocknumber}-{blocknumber}.{hexadecimal}.partial.zst` when it runs into them.

#### Performance improvements

* All module outputs are now cached. (previously, only the last module was cached, along with the "store snapshots", to allow parallel processing).
* Tier2 will now read back mapper outputs (if they exist) to prevent running them again. Additionally, it will not read back the full blocks if its inputs can be satisfied from existing cached mapper outputs.
* Tier2 will skip processing completely if it's processing the last stage and the `output_module` is a mapper that has already been processed (ex: when multiple requests are indexing the same data at the same time)
* Tier2 will skip processing completely if it's processing a stage where all the stores and outputs have been processed and cached.
* Scheduler modification: a stage now waits for the previous stage to have completed the same segment before running, to take advantage of the cached intermediate layers.
* Improved file listing performance for Google Storage backends by 25%!

> [!TIP]
> Concurrent requests on the same module hashes may benefit from the other requests' work to a certain extent (up to 75%!) -- The very first request does most of the work for the other ones.

> [!TIP]
> More caches will increase disk usage and there is no automatic removal of old module caches. The operator is responsible for deleting old module caches.

> [!TIP]
> The cached 'partial' files no longer contain the "trace ID" in their filename, preventing accumulation of "unsquashed" partial store files.
> The system will delete files under '{modulehash}/state' named in this format`{blocknumber}-{blocknumber}.{hexadecimal}.partial.zst` when it runs into them.

#### Metrics

* Readiness metric for Substreams tier1 app is now named `substreams_tier1` (was mistakenly called `firehose` before).
* Added back readiness metric for Substreams tiere app (named `substreams_tier2`).
* Added metric `substreams_tier1_active_worker_requests` which gives the number of active Substreams worker requests a tier1 app is currently doing against tier2 nodes.
* Added metric `substreams_tier1_worker_request_counter` which gives the total Substreams worker requests a tier1 app made against tier2 nodes.

### Flags

* Added `--merger-delete-threads` to customize the number of threads the merger will use to delete files. It's recommended to increase this when using Ceph as S3 storage provider to 25 or higher (due to performance issues with deletes the merger might otherwise not be able to delete one-block files fast enough).

## v2.3.7

* Fixed `tools check merged-blocks` default range when `-r <range>` is not provided to now be `[0, +∞]` (was previously `[HEAD, +∞]`).

* Fixed `tools check merged-blocks` to be able to run without a block range provided.

* Added API Key based authentication to `tools firehose-client` and `tools firehose-single-block-client`, specify the value through environment variable `FIREHOSE_API_KEY` (you can use flag `--api-key-env-var` to change variable's name to something else than `FIREHOSE_API_KEY`).

* Fixed `tools check merged-blocks` examples using block range (range should be specified as `[<start>]?:[<end>]`).

* Added `--substreams-tier2-max-concurrent-requests` to limit the number of concurrent requests to the tier2 Substreams service.

## v2.3.6

* Adding traceID for RPCCalls
* BlockFetcher: added support for WithdrawalsRoot, BlobGasUsed, BlobExcessGas and ParentBeaconRoot fields when fetching blocks from RPC.
* Substreams: add support for `substreams-tier2-max-concurrent-requests` flag to limit the number of concurrent requests to tier2

## v2.3.5

### Substreams

  > [!WARNING]
  > This release deprecates the "RPC Cache (for eth_calls)" feature of substreams: It has been turned off by default and will not be supported in future releases.
  > The RPC cache was a not-well-known feature that cached all eth_calls responses by default and loaded them on each request.
  > It is being deprecated because it has a negative impact on global performance.
  > If you want to cache your eth_call responses, you should do it in a specialized proxy instead of having substreams manage this.
  > Until the feature is completely removed, you can keep the previous behavior by setting the `--substreams-rpc-cache-store-url` flag to a non-empty value (its previous default value was `{data-dir}/rpc-cache`)

* Performance: prevent reprocessing jobs when there is only a mapper in production mode and everything is already cached
* Performance: prevent "UpdateStats" from running too often and stalling other operations when running with a high parallel jobs count
* Performance: fixed bug in scheduler ramp-up function sometimes waiting before raising the number of workers
* Added the output module's hash to the "incoming request" log
* Substreams RPC: add `--substreams-rpc-gas-limit` flag to allow overriding default of 50M. Arbitrum chains behave better with a value of `0` to avoid `intrinsic gas too low (supplied gas 50000000)` errors

### Reader node

* The `reader-node-bootstrap-url` gained the ability to be bootstrapped from a `bash` script.

 If the bootstrap URL is of the form `bash:///<path/to/script>?<parameters>`, the bash script at
 `<path/to/script>` will be executed. The script is going to receive in environment variables the resolved
 reader node variables in the form of `READER_NODE_<VARIABLE_NAME>`. The fully resolved node arguments
 (from `reader-node-arguments`) are passed as args to the bash script. The query parameters accepted are:

 	* `arg=<value>` | Pass as extra argument to the script, prepended to the list of resolved node arguments
 	* `env=<key>%3d<value>` | Pass as extra environment variable as `<key>=<value>` with key being upper-cased (multiple(s) allowed)
 	* `env_<key>=<value>` | Pass as extra environment variable as `<key>=<value>` with key being upper-cased (multiple(s) allowed)
 	* `cwd=<path>` | Change the working directory to `<path>` before running the script
 	* `interpreter=<path>` | Use `<path>` as the interpreter to run the script
 	* `interpreter_arg=<arg>` | Pass `<interpreter_arg>` as arguments to the interpreter before the script path (multiple(s) allowed)

  > [!NOTE]
  > The `bash:///` script support is currently experimental and might change in upcoming releases, the behavior changes will be
    clearly documented here.

## v2.3.4

* Fix JSON decoding in the client tools (firehose-client, print merged-blocks, etc.).

## v2.3.3

### Known issues ###

* The block decoding to JSON is broken in the client tools (firehose-client, print merged-blocks, etc.). Use version v2.3.1

### Hotfix

* Fix block poller panic on v2.3.2

## v2.3.2

### Known issues ###

* This release has a broken RPC poller component. Upgrade to v2.3.3.
* The block decoding to JSON is broken in the client tools (firehose-client, print merged-blocks, etc.). Use version v2.3.1

### Auth and metering

* Add missing metering events for `sf.firehose.v2.Fetch/Block` responses.
* Changed default polling interval in 'continuous authentication' from 10s to 60s, added 'interval' query param to URL.

### Substreams

* Fixed bug in scheduler ramp-up function sometimes waiting before raising the number of workers
* Fixed load-balancing from tier1 to tier2 when using dns:/// (round-robin policy was not set correctly)
* Added `trace_id` in grpc authentication calls
* Bumped connect-go library to new "connectrpc.com/connect" location

## v2.3.1

### Operators

* Firehose blocks that were produced using the RPC Poller will have to be extracted again to fix the Transaction Status and the potential missing receipt (ex: arb-one pre-nitro, Avalanche, Optimism ...)

### Fixes

* Fix race condition in RPC Poller which would cause some missing transaction receipts
* Fix conversion of transaction status from RPC Poller: failed transactions would show up as "status unknown" in firehose blocks.

### Added

* Added the support the FORCE_FINALITY_AFTER_BLOCKS environment variable: setting it to a value like '200' will make the 'reader' mark blocks as final after a maximum of 200 block confirmations, even if the chain implements finality via a beacon that lags behind.

## v2.3.0

* Reduce logging and logging "payload".

* Tools printing Firehose `Block` model to JSON now have `--proto-paths` take higher precedence over well-known types and even the chain itself, the order is `--proto-paths` > `chain` > `well-known` (so `well-known` is lookup last).

* The `tools print one-block` now works correctly on blocks generated by omni-chain `firecore` binary.

* The various health endpoint now sets `Content-Type: application/json` header prior sending back their response to the client.

* The `firehose`, `substreams-tier1` and `substream-tier2` health endpoint now respects the `common-system-shutdown-signal-delay` configuration value meaning that the health endpoint will return `false` now if `SIGINT` has been received but we are still in the shutdown unready period defined by the config value. If you use some sort of load balancer, you should make sure they are configured to use the health endpoint and you should `common-system-shutdown-signal-delay` to something like `15s`.

* Changed `reader` logger back to `reader-node` to fit with the app's name which is `reader-node`.

* Fix `tools compare-blocks` that would fail on new format.

* Fix `substreams` to correctly delete `.partial` files when serving a request that is not on a boundary

## v2.2.2

The Cancun hard fork happened on Goerli and after further review, we decided to change the Protobuf definition for the new `BlockHeader`, `Transaction` and `TransactionReceipt` fields that are related to blob transaction.

We made explicit that those fields are optional in the Protobuf definition which will render them in your language of choice using the appropriate "null" mechanism. For example on Golang, those fields are generated as `BlobGasUsed *uint64` and `ExcessBlobGas *uint64` which will make it clear that those fields are not populated at all.

The affected fields are:

* [BlockHeader.blob_gas_used](./proto/sf/ethereum/type/v2/type.proto#L173), now `optional uint64`.
* [BlockHeader.excess_blob_gas](./proto/sf/ethereum/type/v2/type.proto#L176), now `optional uint64`.
* [TransactionTrace.blob_gas](./proto/sf/ethereum/type/v2/type.proto#L369), now `optional uint64`.
* [TransactionTrace.blob_gas_fee_cap](./proto/sf/ethereum/type/v2/type.proto#L377), now `optional BigInt`.
* [TransactionReceipt.blob_gas_used](./proto/sf/ethereum/type/v2/type.proto#L428), now `optional uint64`.
* [TransactionReceipt.blob_gas_price](./proto/sf/ethereum/type/v2/type.proto#L436), now `optional BigInt`.

This is technically a breaking change for those that could have consumed those fields already but we think he impact is so minimal that it's better to make the change right now.

### Operators

You will need to reprocess a small Goerli range. You should update to new version to produce the newer version and the reprocess from block 10377700 up to when you upgraded to v2.2.2.

The block 10377700 was chosen since it is the block at the time of the first release we did supporting Cancun where we introduced those new field. If you know when you deploy either `v2.2.0` or `v2.2.1`, you should reprocess from that point.

An alternative to reprocessing is updating your blocks by having a [StreamingFast API Token](https://substreams.streamingfast.io/getting-started/quickstart#run-your-first-substreams) and using `fireeth tools download-from-firehose goerli.eth.streamingfast.io:443 -a SUBSTREAMS_API_TOKEN 10377700:<recent block rounded to 100s> <destination>`.

> [!NOTE]
> You should download the blocks to a temporary destination and copy over to your production destination once you have them all.

You can reach to us on Discord if you need help on something.

## v2.2.1

* Updated the documentation for some of the upcoming new Cancun hard-fork fields:
  * [TransactionTrace.blob_gas](./proto/sf/ethereum/type/v2/type.proto#L369)
  * [TransactionReceipt.blob_gas_used](./proto/sf/ethereum/type/v2/type.proto#L428)
  * [TransactionReceipt.blob_gas_price](./proto/sf/ethereum/type/v2/type.proto#L436)

## v2.2.0

### Support for Cancun fork (Goerli: Jan 17th)

* Added support for EIP-4844 (upcoming with activation of Cancun fork), through instrumented go-ethereum nodes with version `fh2.4`. This adds new fields in the Ethereum Block model, fields that will be non-empty when the Ethereum network your pulling have EIP-4844 activated.  The fields in questions are:
  * [Block.system_calls](./proto/sf/ethereum/type/v2/type.proto#L69)
  * [BlockHeader.blob_gas_used](./proto/sf/ethereum/type/v2/type.proto#L173)
  * [BlockHeader.excess_blob_gas](./proto/sf/ethereum/type/v2/type.proto#L176)
  * [BlockHeader.parent_beacon_root](./proto/sf/ethereum/type/v2/type.proto#L179)
  * [TransactionTrace.blob_gas](./proto/sf/ethereum/type/v2/type.proto#L369)
  * [TransactionTrace.blob_gas_fee_cap](./proto/sf/ethereum/type/v2/type.proto#L377)
  * [TransactionTrace.blob_hashes](./proto/sf/ethereum/type/v2/type.proto#L387)
  * [TransactionReceipt.blob_gas_used](./proto/sf/ethereum/type/v2/type.proto#L428)
  * [TransactionReceipt.blob_gas_price](./proto/sf/ethereum/type/v2/type.proto#L436)
  * A new `TransactionTrace.Type` value [TRX_TYPE_BLOB](./proto/sf/ethereum/type/v2/type.proto#L283)

> [!IMPORTANT]
> Operators running Goerli chain will need to upgrade to this version, with this geth node release: <https://github.com/streamingfast/go-ethereum/releases/tag/geth-v1.13.10-fh2.4>

### Substreams server (bumped to v1.3.1)

* Fixed error-passing between tier2 and tier1 (tier1 will not retry sending requests that fail deterministicly to tier2)
* Tier1 will now schedule a single job on tier2, quickly ramping up to the requested number of workers after 4 seconds of delay, to catch early exceptions
* "store became too big" is now considered a deterministic error and returns code "InvalidArgument"

### Misc

* Added `tools poller generic-evm` subcommand. It is identical to optimism/arb-one in feature at the moment and should work for most evm chains.

## v2.1.0

* Bump to major release firehose-core v1.0.0

### Operators

> [!IMPORTANT]
> When upgrading your stack to this release, be sure to upgrade all components simultaneously because the block encapsulation format has changed.
> Blocks that are merged using the new merger will not be readable by previous versions.
> There is no simple way to revert, except by deleting the all the one-blocks and merged-blocks that were produced with this version.

### Changed

* Blocks files (one-blocks and merged) are now stored with a new format using `google.protobuf.any` format. Previous blocks can still be read and processed.

### Added

* Added RPC pollers for Optimism and Arb-one: These can be used from by running the reader-node with `--reader-node-path=/path/to/fireeth` and `--reader-node-arguments="tools poller {optimism|arb-one} [more flags...]"`
* Added `tools fix-any-type` to rewrite the previous merged-blocks (OPTIONAL)

## v2.0.2

* Fixed grpc error code when shutting down: changed from Canceled to Unavailable

## v2.0.1

* Fixed SF_TRACING feature (regression broke the ability to specify a tracing endpoint)
* Fixed substreams GRPC/Connect error codes not propagating correctly
* Firehose connections rate-limiting will now force an (increased) delay of between 1 and 4 seconds (random value)  before refusing a connection when under heavy load

## v2.0.0

### Fixed

* Fixed the `fix-polygon-index` tool (parsing error made it unusable in v2.0.0-rc.1)
* Fixed some false positives in `compare-blocks-rpc`

## v2.0.0-rc.1

### Highlights

This releases refactor `firehose-ethereum` repository to use the common shared Firehose Core library (<https://github.com/streamingfast/firehose-core>) that every single Firehose supported chain should use and follow.

Both at the data level and gRPC level, there is no changes in behavior to all core components which are `reader-node`, `merger`, `relayer`, `firehose`, `substreams-tier1` and `substreams-tier2`.

A lot of changes happened at the operators level however and some superflous mode have been removed, especially around the `reader-node` application. The full changes is listed below, operators should review thoroughly the changelog.

> [!IMPORTANT]
> It's important to emphasis that at the data level, nothing changed, so reverting to 1.4.22 in case of a problem is quite easy and no special data migration is required outside of changing back to the old set of flags that was used before.

#### Operators

You will find below the detailed upgrade procedure for the configuration file operators usually use. If you are using the flags based approach, simply update the corresponding flags.

> [!IMPORTANT]
> We have had reports of older versions of this software creating corrupted merged-blocks-files (with duplicate or out-of-bound blocks)
> This release adds additional validation of merged-blocks to prevent serving duplicate blocks from the firehose or substreams service.
> This may cause service outage if you have produced those blocks or downloaded them from another party who was affected by this bug.
> See the **Finding and fixing corrupted merged-blocks-files** to see how you can prevent service outage.

##### Quick Upgrade

Here a bullet list for upgrading your instance, we still recommend to fully read each section below, the list here can serve as a check list. The list below is done in such way that you get back the same "instance" as before. The listening addresses changes can be omitted as long as you update other tools to account for the port changes list your load balancer.

* Add config `config-file: ./sf.yaml` if not present already
* Add config `data-dir: ./sf-data` if not present already
* Rename config `verbose` to `log-verbosity` if present
* Add config `common-blocks-cache-dir: ./sf-data/blocks-cache` if not present already
* Remove config `common-chain-id` if present
* Remove config `common-deployment-id` if present
* Remove config `common-network-id` if present
* Add config `common-live-blocks-addr: :13011` if not present already
* Add config `relayer-grpc-listen-addr: :13011` if `common-live-blocks-addr` has been added in previous step
* Add config `reader-node-grpc-listen-addr: :13010` if not present already
* Add config `relayer-source: :13010` if `reader-node-grpc-listen-addr` has been added in previous step
* Remove config `reader-node-enforce-peers` if present
* Remove config `reader-node-log-to-zap` if present
* Remove config `reader-node-ipc-path` if present
* Remove config `reader-node-type` if present
* Replace config `reader-node-arguments: +--<flag1> --<flag2> ...` by `reader-node-arguments: --networkid=<network-id> --datadir={node-data-dir} --port=30305 --http --http.api=eth,net,web3 --http.port=8547 --http.addr=0.0.0.0 --http.vhosts=* --firehose-enabled --<flag1> --<flag2> ...`

  > [!NOTE]
  > The `<network-id>` is dynamic and should be replace with a literal value like `1` for Ethereum Mainnet. The `{node-data-dir}` value is actually a templating value that is going o be resolved for you (resolves to value of config `reader-node-data-dir`).!

  > [!IMPORTANT]
  > Ensure that `--firehose-enabled` is part of the flag! Moreover, tweak flags to avoid repetitions if your were overriding some of them.

* Remove `node` under `start: args:` list
* Add config `merger-grpc-listen-addr: :13012` if not present already
* Add config `firehose-grpc-listen-addr: :13042` if not present already
* Add config `substreams-tier1-grpc-listen-addr: :13044` if not present already
* Add config `substreams-tier1-grpc-listen-addr: :13044` if not present already
* Add config `substreams-tier2-grpc-listen-addr: :13045` if not present already
* Add config `substreams-tier1-subrequests-endpoint: :13045` if `substreams-tier1-grpc-listen-addr` has been added in previous step
* Replace config `combined-index-builder` to `index-builder` under `start: args:` list
* Rename config `common-block-index-sizes` to `common-index-block-sizes` if present
* Rename config `combined-index-builder-grpc-listen-addr` to `index-builder-grpc-listen-addr` if present
* Add config `index-builder-grpc-listen-addr: :13043` if you didn't have `combined-index-builder-grpc-listen-addr` previously
* Rename config `combined-index-builder-index-size` to `index-builder-index-size` if present
* Rename config `combined-index-builder-start-block` to `index-builder-start-block` if present
* Rename config `combined-index-builder-stop-block` to `index-builder-stop-block` if present
* Replace any occurrences of `{sf-data-dir}` to `{data-dir}` in any of your configuration values if present

#### Common Changes

* The default value for `config-file` changed from `sf.yaml` to `firehose.yaml`. If you didn't had this flag defined and wish to keep the old default, define `config-file: sf.yaml`.

* The default value for `data-dir` changed from `sf-data` to `firehose-data`. If you didn't had this flag defined before, you should either move `sf-data` to `firehose-data` or define `data-dir: sf-data`.

  > [!NOTE]
  > This is an important change, forgetting to change it will change expected locations of data leading to errors or wrong data.

* **Deprecated** The `{sf-data-dir}` templating argument used in various flags to resolve to the `--data-dir=<location>` value has been deprecated and should now be simply `{data-dir}`. The older replacement is still going to work but you should replace any occurrences of `{sf-data-dir}` in your flag definition by `{data-dir}`.

* The default value for `common-blocks-cache-dir` changed from `{sf-data-dir}/blocks-cache` to `file://{data-dir}/storage/blocks-cache`. If you didn't had this flag defined and you had `common-blocks-cache-enabled: true`, you should define `common-blocks-cache-dir: file://{data-dir}/blocks-cache`.

* The default value for `common-live-blocks-addr` changed from `:13011` to `:10014`. If you didn't had this flag defined and wish to keep the old default, define `common-live-blocks-addr: 13011` and ensure you also modify `relayer-grpc-listen-addr: :13011` (see next entry for details).

* The Go module `github.com/streamingfast/firehose-ethereum/types` has been removed, if you were depending on `github.com/streamingfast/firehose-ethereum/types` in your project before, depend directly on `github.com/streamingfast/firehose-ethereum` instead.

  > [!NOTE]
  > This will pull much more dependencies then before, if you're reluctant of such additions, talk to us on Discord and we can offer alternatives depending on what you were using.

* The config value `verbose` has been renamed to `log-verbosity` keeping the same semantic and default value as before

  > [!NOTE]
  > The short flag version is still `-v` and can still be provided multiple times like `-vvvv`.

#### App `reader-node` changes

This change will impact all operators currently running Firehose on Ethereum so it's important to pay attention to the upgrade procedure below, if you are unsure of something, reach to us on [Discord](https://discord.gg/jZwqxJAvRs).

Before this release, the `reader-node` app was managing for you a portion of the `reader-node-arguments` configuration value, prepending some arguments that would be passed to `geth` when invoking it, the list of arguments that were automatically provided before:

* `--networkid=<value of config value 'common-network-id'>`
* `--datadir=<value of config value 'reader-node-data-dir'>`
* `--ipcpath=<value of config value 'reader-node-ipc-path'>`
* `--port=30305`
* `--http`
* `--http.api=eth,net,web3`
* `--http.port=8547`
* `--http.addr=0.0.0.0`
* `--http.vhosts=*`
* `--firehose-enabled`

We have now removed those magical additions and operators are now responsible of providing the flags they required to properly run a Firehose-enabled native `geth` node. The `+` sign that was used to append/override the flags has been removed also since no default additions is performed, the `+` was now useless. To make some flag easier to define and avoid repetition, a few templating variable can be used within the `reader-node-arguments` value:

* `{data-dir}`         The current data-dir path defined by the config value `data-dir`
* `{node-data-dir}`    The node data dir path defined by the flag `reader-node-data-dir`
* `{hostname}`         The machine's hostname
* `{start-block-num}`  The resolved start block number defined by the flag `reader-node-start-block-num` (can be overwritten)
* `{stop-block-num}`   The stop block number defined by the flag `reader-node-stop-block-num`

As an example, if you provide the config value `reader-node-data-dir=/var/geth` for example, then you could use `reader-node-arguments: --datadir={node-data-dir}` and that would resolve to `reader-node-arguments: --datadir=/var/geth` for you.

> [!NOTE]
> The `reader-node-arguments` is a string that is parsed using Shell word splitting rules which means for example that double quotes are supported like `--datadir="/var/with space/path"` and the argument will be correctly accepted. We use <https://github.com/kballard/go-shellquote> as your parsing library.

We also removed the following `reader-node` configuration value:

* `reader-node-type` (No replacement needed, just remove it)
* `reader-node-ipc-path` (If you were using that, define it manually using `geth` flag `--ipcpath=...`)
* `reader-node-enforce-peers` (If you were using that, use a `geth` config file to add static peers to your node, read about static peers for `geth` on the Web)

Default listening addresses changed also to be the same on all `firehose-<...>` project, meaning consistent ports across all chains for operators. The `reader-node-grpc-listen-addr` default listen address went from `:13010` to `:10010` and `reader-node-manager-api-addr` from `:13009` to `:10011`. If you have no occurrences of `13010` or `13009` in your config file or your scripts, there is nothing to do. Otherwise, feel free to adjust the default port to fit your needs, if you do change `reader-node-grpc-listen-addr`, ensure `--relayer-source` is also updated as by default it points to `:10010`.

Here an example of the required changes.

Change:

```yaml
start:
  args:
  - ...
  - reader-node
  - ...
  flags:
    ...
    reader-node-bootstrap-data-url: ./reader/genesis.json
    reader-node-enforce-peers: localhost:13041
    reader-node-arguments: +--firehose-genesis-file=./reader/genesis.json --authrpc.port=8552
    reader-node-log-to-zap: false
    ...
```

To:

```yaml
start:
  args:
  - ...
  - reader-node
  - ...
  flags:
    ...
    reader-node-bootstrap-data-url: ./reader/genesis.json
    reader-node-arguments:
      --networkid=1515
      --datadir={node-data-dir}
      --ipcpath={data-dir}/reader/ipc
      --port=30305
      --http
      --http.api=eth,net,web3
      --http.port=8547
      --http.addr=0.0.0.0
      --http.vhosts=*
      --firehose-enabled
      --firehose-genesis-file=./reader/genesis.json
      --authrpc.port=8552
    ...
```

> [!NOTE]
> Adjust the `--networkid=1515` value to fit your targeted chain, see <https://chainlist.org/> for a list of Ethereum chain and their `network-id` value.

#### App `node` removed

In previous version of `firehose-ethereum`, it was possible to use the `node` app to launch managed "peering/backup/whatever" Ethereum node, this is not possible anymore. If you were using the `node` app previously, like in this config:

```yaml
start:
  args:
  - ...
  - node
  - ...
  flags:
    ...
    node-...
```

You must now remove the `node` app from `args` and any flags starting with `node-`. The migration path is to run those on your own without the use of `fireeth` and using whatever tools fits your desired needs.

We have completely drop support to concentrate on the core mission of Firehose which is to run reader nodes to extract Firehose blocks from it.

> **Note** This is about the `node` app and **not** the `reader-node`, we think usage of this app is minimal/inexistent.

#### Rename of `combined-index-builder` to `index-builder`

The app has been renamed to simply `index-builder` and the flags has been completely renamed removing the prefix `combined-` in front of them.

Change:

```yaml
start:
  args:
  - ...
  - combined-index-builder
  - ...
  flags:
    ...
    combined-index-builder-grpc-listen-addr: ":9999"
    combined-index-builder-index-size: 10000
    combined-index-builder-start-block: 0
    combined-index-builder-stop-block: 0
    ...
```

To:

```yaml
start:
  args:
  - ...
  - index-builder
  - ...
  flags:
    ...
    index-builder-grpc-listen-addr: ":9999"
    index-builder-index-size: 10000
    index-builder-start-block: 0
    index-builder-stop-block: 0
    ...
```

* Flag `common-block-index-sizes` has been renamed to `common-index-block-sizes`.

> [!NOTE]
> Rename only configuration item you had previously defined, do not copy paste verbatim example above.

#### App `relayer` changes

* The default value for `relayer-grpc-listen-addr` changed from `:13011` to `:10014`. If you didn't had this flag defined and wish to keep the old default, define `relayer-grpc-listen-addr: 13011` and ensure you also modify `common-live-blocks-addr: :13011` (see previous entry for details).

* The default value for `relayer-source` changed from `:13010` to `:10010`. If you didn't had this flag defined and wish to keep the old default, define `relayer-source: 13010` and ensure you also modify `reader-node-grpc-listen-addr: :13010`.

  > [!NOTE]
  > Must align with `reader-node-grpc-listen-addr`!

#### App `firehose` changes

* The default value for `firehose-grpc-listen-addr` changed from `:13042` to `:10015`. If you didn't had this flag defined and wish to keep the old default, define `firehose-grpc-listen-addr: :13042`.
* Firehose logs now include auth information (userID, keyID, realIP) along with blocks + egress bytes sent.

#### App `merger` changed

* The default value for `merger-grpc-listen-addr` changed from `:13012` to `:10012`. If you didn't had this flag defined and wish to keep the old default, define `merger-grpc-listen-addr: :13012`.

#### App `substreams-tier1` and `substreams-tier2` changed

* The default value for `substreams-tier1-grpc-listen-addr` changed from `:13044` to `:10016`. If you didn't had this flag defined and wish to keep the old default, define `substreams-tier1-grpc-listen-addr: :13044`.

* The default value for `substreams-tier1-subrequests-endpoint` changed from `:13045` to `:10017`. If you didn't had this flag defined and wish to keep the old default, define `substreams-tier1-subrequests-endpoint: :13044`.

  > [!NOTE]
  > Must align with `substreams-tier1-grpc-listen-addr`!

* The default value for `substreams-tier2-grpc-listen-addr` changed from `:13045` to `:10017`. If you didn't had this flag defined and wish to keep the old default, define `substreams-tier2-grpc-listen-addr: :13045`.

#### Protobuf model changes

* Added field `DetailLevel` (Base, Extended(default)) to `sf.ethereum.type.v2.Block` to distinguish the new blocks produced from polling RPC (base) from the blocks normally produced with firehose instrumentation (extended)

#### Tools changes

* Added command `tools fix-bloated-merged-blocks` to go through a range of possibly corrupted merged-blocks (with duplicates and out-of-range blocks) and try to fix them, writing the fixed merged-blocks files to another destination.

#### Removed

* Transform `sf.ethereum.transform.v1.LightBlock` is not supported, this has been deprecated for a long time and should not be used anywhere.

#### Finding and fixing corrupted merged-blocks files

You may have certain merged-blocks files (most likely OLD blocks) that contain more than 100 blocks (with duplicate or extra out-of-bound blocks)

* Find the affected files by running the following command (can be run multiple times in parallel, over smaller ranges)

```
tools check merged-blocks-batch <merged-blocks-store> <start> <stop>
```

* If you see any affected range, produce fixed merged-blocks files with the following command, on each range:

```
tools fix-bloated-merged-blocks <merged-blocks-store> <output-store> <start>:<stop>
```

* Copy the merged-blocks files created in output-store over to the your merged-blocks-store, replacing the corrupted files.

# v1.4.22

* Fixed a regression where `reader-node-role` was changed to `dev` by default, putting back the default `geth` value.

## v1.4.21

* Bump Substreams to `v1.1.20` with a fix for some minor bug fixes related to start block processing

## v1.4.20

### Added

* Added `tools poll-rpc-blocks` command to launch an RPC-based poller that acts as a firehose extractor node, printing base64-encoded protobuf blocks to stdout (used by the 'dev' node-type). It creates "light" blocks, without traces and ordinals.
* Added `--dev` flag to the `start` command to simplify running a local firehose+substreams stack from a development node (ex: Hardhat).
  * This flag overrides the `--reader-node-path`, instead pointing to the fireeth binary itself.
  * This flag overrides the `--reader-node-type`, setting it to `dev` instead of `geth`.
    This node type has the following default `reader-node-arguments`: `tools poll-rpc-blocks http://localhost:8545 0`
  * It also removes `node` from the list of default apps

### Fixed

* Substreams: fixed metrics calculations (per-module processing-time and external calls were wrong)
* Substreams: fixed immediate EOF when streaming from block 0 to (unbounded) in dev mode

## v1.4.19

* Bumped substreams to `v1.1.18` with a regression fix for when a substreams has a start block in the reversible segment

## v1.4.18

* Bumped substreams to `v1.1.17` with fix `missing decrement on metrics`substreams_active_requests`

## v1.4.17

### Added

The `--common-auth-plugin` got back the ability to use `secret://<expected_secret>?[user_id=<user_id>]&[api_key_id=<api_key_id>]` in which case request are authenticated based on the `Authorization: Bearer <actual_secret>` and continue only if `<actual_secret> == <expected_secret>`.

### Changed

* Bumped substreams to `v1.1.16` with support of metrics `substreams_active_requests` and `substreams_counter`

## v1.4.16

### Operators of Polygon/Mumbai chains

* If you started reprocessing the blockchain blocks using release v1.4.14 or v1.4.15, you will need to run the following command to fix the blocks affected by another bug:
  `fireeth tools fix-polygon-index /your/merged/blocks /temporary/destination 0 48200000` (note that you can run multiple instances of this command in parallel to cover the range of blocks from 0 to current HEAD in smaller chunks)

### Fixed

* Fix another data issue found in polygon blocks: blocks that contain a single "system" transaction have "Index=1" for that transaction instead of "Index=0"

## v1.4.15

### Fixed

* (Substreams) fixed regressions for relative start-blocks for substreams (see <https://github.com/streamingfast/substreams/releases/tag/v1.1.14>)

## v1.4.14

### Operators

If you are indexing Polygon or Mumbai chains, you will need to reprocess the chain from genesis, as your existing Firehose blocks are missing some system transactions.

As always, this can be done with multiple client nodes working in parallel on different chain's segment if you have snapshots at various block heights.

Golang `1.21+` is now also required to build the project.

### Fixed

* Fixed post-processing of polygon blocks: some system transactions were not "bundled" correctly.
* (Substreams) fixed validations for invalid start-blocks (see <https://github.com/streamingfast/substreams/releases/tag/v1.1.13>)

### Added

* Added `tools compare-oneblock-rpc` command to perform a validation between a firehose 'one-block-file' blocks+trx+logs fetched from an RPC endpoint

### Changed

* The `tools print` subcommands now use hex to encode values instead of base64, making them easier to use

## v1.4.13

> [!IMPORTANT]
> The Substreams service exposed from this version will send progress messages that cannot be decoded by substreams clients prior to v1.1.12.
> Streaming of the actual data will not be affected. Clients will need to be upgraded to properly decode the new progress messages.

### Changed

* Bumped substreams to `v1.1.12` to support the new progress message format. Progression now relates to **stages** instead of modules. You can get stage information using the `substreams info` command starting at version `v1.1.12`.

### Added

* added `tools compare-blocks-rpc` command to perform a validation between firehose blocks and blocks+trx+logs fetched from an RPC endpoint

### Fixed

* More tolerant retry/timeouts on filesource (prevent "Context Deadline Exceeded")

## v1.4.12

### Highlights

#### Operators

This release mainly brings `reader-node` Firehose Protocol 2.3 support for all networks and not just Polygon. This is important for the upcoming release of Firehose-enabled `geth` version 1.2.11 and 1.2.12 that are going to be releases shortly.

Golang `1.20+` is now also required to build the project.

### Added

* Support reader node Firehose Protocol 2.3 on all networks now (and not just Polygon).

### Removed

* Removed `--substreams-tier1-request-stats` and `--substreams-tier1-request-stats` (substreams request-stats are now always sent to clients)

### Fixed

* `tools check merged-blocks` now correctly prints missing block gaps even without print-full or print-stats.

### Changed

* Now requires Go 1.20+ to compile the project.
* Substreams bumped: better "Progress" messages

## v1.4.11

### Fixes

* Bumped `firehose` and `substreams` library to fix a bug where live blocks were not metered correctly.

## v1.4.10

### Fixes

* Fixed: jobs would hang when flags `--substreams-state-bundle-size` and `--substreams-tier1-subrequests-size` had different values. The latter flag has been completely **removed**, subrequests will be bound to the state bundle size.

### Added

* Added support for *continuous authentication* via the grpc auth plugin (allowing cutoff triggered by the auth system).

## v1.4.9

### Highlights

#### Substreams State Store Selection

The `substreams` server now accepts `X-Sf-Substreams-Cache-Tag` header to select which Substreams state store URL should be used by the request. When performing a Substreams request, the servers will pick the state store based on the header. This enable consumers to stay on the same cache version when the operators needs to bump the data version (reasons for this could be a bug in Substreams software that caused some cached data to be corrupted on invalid).

To benefit from this, operators that have a version currently in their state store URL should move the version part from `--substreams-state-store-url` to the new flag `--substreams-state-store-default-tag`. For example if today you have in your config:

```yaml
start:
  ...
  flags:
    substreams-state-store-url: /<some>/<path>/v3
```

You should convert to:

```yaml
start:
  ...
  flags:
    substreams-state-store-url: /<some>/<path>
    substreams-state-store-default-tag: v3
```

#### Substreams Scheduler Improvements for Parallel Processing

The `substreams` scheduler has been improved to reduce the number of required jobs for parallel processing. This affects `backprocessing` (preparing the states of modules up to a "start-block") and `forward processing` (preparing the states and the outputs to speed up streaming in production-mode).

Jobs on `tier2` workers are now divided in "stages", each stage generating the partial states for all the modules that have the same dependencies. A `substreams` that has a single store won't be affected, but one that has 3 top-level stores, which used to run 3 jobs for every segment now only runs a single job per segment to get all the states ready.

### Operators Upgrade

The app `substreams-tier1` and `substreams-tier2` should be upgraded concurrently. Some calls will fail while versions are misaligned.

### Backend Changes

* Substreams bumped to version v1.1.9
* Authentication plugin `trust` can now specify an exclusive list of `allowed` headers (all lowercase), ex: `trust://?allowed=x-sf-user-id,x-sf-api-key-id,x-real-ip,x-sf-substreams-cache-tag`
* The `tier2` app no longer uses the `common-auth-plugin`, `trust` will always be used, so that `tier1` can pass down its headers (ex: `X-Sf-Substreams-Cache-Tag`).

## v1.4.8

### Fixed

* Fixed a bug in `substreams-tier1` and `substreams-tier2` which caused "live" blocks to be sent while the stream previously received block(s) were historic.

### Added

* Added a check for readiness of the `dauth` provider when answering "/healthz" on firehose and substreams

### Changed

* Changed `--substreams-tier1-debug-request-stats` to `--substreams-tier1-request-stats` which enabled request stats logging on Substreams Tier1
* Changed `--substreams-tier2-debug-request-stats` to `--substreams-tier2-request-stats` which enabled request stats logging on Substreams Tier2

## v1.4.7

* Fixed an occasional panic in substreams-tier1 caused by a race condition
* Fixed the grpc error codes for substreams tier1: Unauthenticated on bad auth, Canceled (endpoint is shutting down, please reconnect) on shutdown
* Fixed the grpc healthcheck method on substreams-tier1 (regression)
* Fixed the default value for flag `common-auth-plugin`: now set to 'trusted://' instead of panicking on removed 'null://'

## v1.4.6

### Changed

* Substreams (@v1.1.6) is now out of the `firehose` app, and must be started using `substreams-tier1` and `substreams-tier2` apps!
* Most substreams-related flags have been changed:
  * common: `--substreams-rpc-cache-chunk-size`,`--substreams-rpc-cache-store-url`,`--substreams-rpc-endpoints`,`--substreams-state-bundle-size`,`--substreams-state-store-url`
  * tier1: `--substreams-tier1-debug-request-stats`,`--substreams-tier1-discovery-service-url`,`--substreams-tier1-grpc-listen-addr`,`--substreams-tier1-max-subrequests`,`--substreams-tier1-subrequests-endpoint`,`--substreams-tier1-subrequests-insecure`,`--substreams-tier1-subrequests-plaintext`,`--substreams-tier1-subrequests-size`
  * tier2: `--substreams-tier2-discovery-service-url`,`--substreams-tier2-grpc-listen-addr`
* Some auth plugins have been removed, the new available plugins for `--common-auth-plugins` are `trust://` and `grpc://`. See <https://github.com/streamingfast/dauth> for details
* Metering features have been added, the available plugins for `--common-metering-plugin` are `null://`, `logger://`, `grpc://`. See <https://github.com/streamingfast/dmetering> for details

### Added

* Support for reader node Firehose Protocol 2.3 (for parallel processing of transactions, added to polygon 'bor' v0.4.0)

### Removed

* Removed the `tools upgrade-merged-blocks` command. Normalization is now part of consolereader within 'codec', not the 'types' package, and cannot be done a posteriori.
* Updated metering to fix dependencies

## v1.4.5

* Updated metering (bumped versions of `dmetering`, `dauth`, and `firehose` libraries.)
* Fixed firehose service healthcheck on shutdown
* Fixed panic on download-blocks-from-firehose tool

## v1.4.4

#### Operators

* When upgrading a substreams server to this version, you should delete all existing module caches to benefit from deterministic output

### Substreams changes

* Switch default engine from `wasmtime` to `wazero`
* Prevent reusing memory between blocks in wasm engine to fix determinism
* Switch our store operations from bigdecimal to fixed point decimal to fix determinism
* Sort the store deltas from `DeletePrefixes()` to fix determinism
* Implement staged module execution within a single block.
* "Fail fast" on repeating requests with deterministic failures for a "blacklist period", preventing waste of resources
* SessionInit protobuf message now includes resolvedStartBlock and MaxWorkers, sent back to the client

## v1.4.3

### Highlights

* This release brings an update to `substreams` to `v1.1.4` which includes the following:
  * Changes the module hash computation implementation to allow reusing caches accross substreams that 'import' other substreams as a dependency.
  * Faster shutdown of requests that fail deterministically
  * Fixed memory leak in RPC calls

### Note for Operators

> **Note** This upgrade procedure is applies if your Substreams deployment topology includes both `tier1` and `tier2` processes. If you have defined somewhere the config value `substreams-tier2: true`, then this applies to you, otherwise, if you can ignore the upgrade procedure.

The components should be deployed simultaneously to `tier1` and `tier2`, or users will end up with backend error(s) saying that some partial file are not found. These errors will be resolved when both tiers are upgraded.

### Added

* Added Substreams scheduler tracing support. Enable tracing by setting the ENV variables `SF_TRACING` to one of the following:
  * `stdout://`
  * `cloudtrace://[host:port]?project_id=<project_id>&ratio=<0.25>`
  * `jaeger://[host:port]?scheme=<http|https>`
  * `zipkin://[host:port]?scheme=<http|https>`
  * `otelcol://[host:port]`

## v1.4.2

### Highlights

* This release brings an update to `substreams` to `v1.1.3` which includes the following:
  * Fixes an important bug that could have generated corrupted store state files. This is important for developers and operators.
  * Fixes for race conditions that would return a failure when multiple identical requests are backprocessing.
  * Fixes and speed/scaling improvements around the engine.

### Note for Operators

> **Note** This upgrade procedure is applies if your Substreams deployment topology includes both `tier1` and `tier2` processes. If you have defined somewhere the config value `substreams-tier2: true`, then this applies to you, otherwise, if you can ignore the upgrade procedure.

This release includes a small change in the internal RPC layer between `tier1` processes and `tier2` processes. This change requires an ordered upgrade of the processes to avoid errors.

The components should be deployed in this order:

1. Deploy and roll out `tier1` processes first
2. Deploy and roll out `tier2` processes in second

If you upgrade in the wrong order or if somehow `tier2` processes start using the new protocol without `tier1` being aware, user will end up with backend error(s) saying that some partial file are not found. Those will be resolved only when `tier1` processes have been upgraded successfully.

## v1.4.1

### Fixed

* Substreams running without a specific tier2 `substreams-client-endpoint` will now expose tier2 service `sf.substreams.internal.v2.Substreams` so it can be used internally.

> **Warning**
> If you don't use dedicated tier2 nodes, make sure that you don't expose `sf.substreams.internal.v2.Substreams` to the public (from your load-balancer or using a firewall)

### Breaking changes

* flag `substreams-partial-mode-enabled` renamed to `substreams-tier2`
* flag `substreams-client-endpoint` now defaults to empty string, which means it is its own client-endpoint (as it was before the change to protocol V2)

## v1.4.0

### Substreams RPC protocol V2

Substreams protocol changed from `sf.substreams.v1.Stream/Blocks` to `sf.substreams.rpc.v2.Stream/Blocks` for client-facing service. This changes the way that substreams clients are notified of chain reorgs.
All substreams clients need to be upgraded to support this new protocol.

See <https://github.com/streamingfast/substreams/releases/tag/v1.1.1> for details.

### Added

* `firehose-client` tool now accepts `--limit` flag to only send that number of blocks. Get the latest block like this: `fireeth tools firehose-client <endpoint> --limit=1 -- -1 0`

## v1.3.8

### Highlights

This is a bug fix release for node operators that are about to upgrade to Shanghai release. The Firehose instrumented `geth` compatible with Shanghai release introduced a new message `CANCEL_BLOCK`. It seems in some circumstances, we had a bug in the console reader that was actually panicking but the message was received but no block was actively being assembled.

This release fix this bogus behavior by simply ignoring `CANCEL_BLOCK` message when there is no active block which is harmless. Every node operators that upgrade to <https://github.com/streamingfast/go-ethereum/releases/tag/geth-v1.11.5-fh2.2> should upgrade to this version.

> **Note** There is no need to update the Firehose instrumented `geth` binary, only `fireeth` needs to be bumped if you already are at the latest `geth` version.

### Fixed

* Fixed a bug on console reader when seeing `CANCEL_BLOCK` on certain circumstances.

### Changed

* Now using Golang 1.20 for building releases.

* Changed default value of flag `substreams-sub-request-block-range-size` from `1000` to `10000`.

## v1.3.7

### Fixed

* Fixed a bug in data normalization for Polygon chain which would cause panics on certain blocks.

### Added

* Support for gcp `archive` types of snapshots

## v1.3.6

### Highlights

* This release implements the new `CANCEL_BLOCK` instruction from Firehose protocol 2.2 (`fh2.2`), to reject blocks that failed post-validation.
* This release fixes polygon "StateSync" transactions by grouping the calls inside an artificial transaction.

If you had previous blocks from a Polygon chain (bor), you will need to reprocess all your blocks from the node because some StateSync transactions may be missing on some blocks.

#### Operators

This release now supports the new Firehose node exchange format 2.2 which introduced a new exchanged message `CANCEL_BLOCK`. This has an implication on the Firehose instrumented `Geth` binary you can use with the release.

* If you use Firehose instrumented `Geth` binary tagged `fh2.2` (like `geth-v1.11.4-fh2.2-1`), you must use `firehose-ethereum` version `>= 1.3.6`
* If you use Firehose instrumented `Geth` binary tagged `fh2.1` (like `geth-v1.11.3-fh2.1`), you can use `firehose-ethereum` version `>= 1.0.0`

New releases of Firehose instrumented `Geth` binary for all chain will soon all be tagged `fh2.2`, so upgrade to `>= 1.3.6` of `firehose-ethereum` will be required.

## v1.3.5

### Highlights

This release is required if you run on Goerli and is mostly about supporting the upcoming Shanghai fork that has been activated on Goerli on March 14th.

### Changed

* Added support for `withdrawal` balance change reason in block model, this is required for running on most recent Goerli Shanghai hard fork.
* Added support for `withdrawals_root` on `Header` in the block model, this will be populated only if the chain has activated Shanghai hard fork.
* `--substreams-max-fuel-per-block-module` will limit the number of wasmtime instructions for a single module in a single block.

## v1.3.4

### Highlights

#### Fixed the 'upgrade-merged-blocks' from v2 to v3

Blocks that were migrated from v2 to v3 using the 'upgrade-merged-blocks' should now be considered invalid.
The upgrade mechanism did not correctly fix the "caller" on DELEGATECALLs when these calls were nested under another DELEGATECALL.

You should run the `upgrade-merged-blocks` again if you previously used 'v2' blocks that were upgraded to 'v3'.

#### Backoff mechanism for bursts

This mechanism uses a leaky-bucket mechanism, allowing an initial burst of X connections, allowing a new connection every Y seconds or whenever an existing connection closes.

Use `--firehose-rate-limit-bucket-size=50` and `--firehose-rate-limit-bucket-fill-rate=1s` to allow 50 connections instantly, and another connection every second.
Note that when the server is above the limit, it waits 500ms before it returns codes.Unavailable to the client, forcing a minimal back-off.

### Fixed

* Substreams `RpcCall` object are now validated before being performed to ensure they are correct.
* Substreams `RpcCall` JSON-RPC code `-32602` is now treated as a deterministic error (invalid request).
* `tools compare-blocks` now correctly handle segment health reporting and properly prints all differences with `-diff`.
* `tools compare-blocks` now ignores 'unknown fields' in the protobuf message, unless `--include-unknown-fields=true`
* `tools compare-blocks` now ignores when a block bundle contains the 'last block of previous bundle' (a now-deprecated feature)

### Added

* support for "requester pays" buckets on Google Storage in url, ex: `gs://my-bucket/path?project=my-project-id`
* substreams were also bumped to current March 1st develop HEAD

## v1.3.3

### Changed

* Increased gRPC max received message size accepted by Firehose and Substreams gRPC endpoints to 25 MiB.

### Removed

* Command `fireeth init` has been removed, this was a leftover from another time and the command was not working anyway.

### Added

* flag `common-auto-max-procs` to optimize go thread management using github.com/uber-go/automaxprocs
* flag `common-auto-mem-limit-percent` to specify GOMEMLIMIT based on a percentage of available memory

## v1.3.2

### Updated

* Updated to Substreams version `v0.2.0` please refer to [release page](https://github.com/streamingfast/substreams/releases/tag/v0.2.0) for further info about Substreams changes.

### Changed

* **Breaking** Config value `substreams-stores-save-interval` and `substreams-output-cache-save-interval` have been merged together as a single value to avoid potential bugs that would arise when the value is different for those two. The new configuration value is called `substreams-cache-save-interval`.

  * To migrate, remove usage of `substreams-stores-save-interval: <number>` and `substreams-output-cache-save-interval: <number>` if defined in your config file and replace with `substreams-cache-save-interval: <number>`, if you had two different value before, pick the biggest of the two as the new value to put. We are currently setting to `1000` for Ethereum Mainnet.

### Fixed

* Fixed various issues with `fireeth tools check merged-blocks`
  * The `stopWalk` error is not reported as a real `error` anymore.
  * `Incomplete range` should now be printed more accurately.

## v1.3.1

* Release made to fix our building workflows, nothing different than [v1.3.0](#v130).

## v1.3.0

### Changed

* Updated to Substreams `v0.1.0`, please refer to [release page](https://github.com/streamingfast/substreams/releases/tag/v0.1.0) for further info about Substreams changes.

    > **Warning** The state output format for `map` and `store` modules has changed internally to be more compact in Protobuf format. When deploying this new version and using Substreams feature, previous existing state files should be deleted or deployment updated to point to a new store location. The state output store is defined by the flag `--substreams-state-store-url` flag.

### Added


* New Prometheus metric `console_reader_block_read_count` can be used to obtain a block rate of how many blocks were read from the node over a period of time.

* Added `--header-only` support on `fireeth tools firehose-client`.

* Added `HeaderOnly` transform that can be used to return only the Block's header a few top-level fields `Ver`, `Hash`, `Number` and `Size`.

* Added `fireeth tools firehose-prometheus-exporter` to use as a client-side monitoring tool of a Firehose endpoint.

### Deprecated

* **Deprecated** `LightBlock` is deprecated and will be removed in the next major version, it's goal is now much better handled by `CombineFilter` transform or `HeaderOnly` transform if you required only Block's header.

## v1.2.2

* Hotfix 'nil pointer' panic when saving uninitialized cache.

## v1.2.1

### Substreams improvements

#### Performance

* Changed cache file format for stores and outputs (faster with vtproto) -- requires removing the existing state files.
* Various improvements to scheduling.

#### Fixes

* Fixed `eth_call` handler not flagging `out of gas` error as deterministic.
* Fixed Memory leak in wasmtime.

### Merger fixes

* Removed the unused 'previous' one-block in merged-blocks (99 inside bundle:100).
* Fix: also prevent rare bug of bundling "very old" one-blocks in merged-blocks.

## v1.2.0

### Added

* Added `sf.firehose.v2.Fetch/Block` endpoint on firehose, allows fetching single block by num, num+ID or cursor.
* Added `tools firehose-single-block-client` to call that new endpoint.

### Changed

* Renamed tools `normalize-merged-blocks` to `upgrade-merged-blocks`.

### Fixed

* Fixed `common-blocks-cache-dir` flag's description.
* Fixed `DELEGATECALL`'s `caller` (a.k.a `from`). -> requires upgrade of blocks to `version: 3`
* Fixed `execution aborted (timeout = 5s)` hard-coded timeout value when detecting in Substreams if `eth_call` error response was deterministic.

### Upgrade Procedure

Assuming that you are running a firehose deployment v1.1.0 writing blocks to folders `/v2-oneblock`, `/v2-forked` and `/v2`,
you will deploy a new setup that writes blocks to folders `/v3-oneblock`, `v3-forked` and `/v3`

This procedure describes an upgrade without any downtime. With proper parallelization, it should be possible to complete this upgrade within a single day.

1. Launch a new reader with this code, running instrumented geth binary: <https://github.com/streamingfast/go-ethereum/releases/tag/geth-v1.10.25-fh2.1>
   (you can start from a backup that is close to head)
2. Upgrade your merged-blocks from `version: 2` to `version: 3` using `fireeth tools upgrade-merged-blocks /path/to/v2 /path/to/v3 {start} {stop}`
   (you can run multiple upgrade commands in parallel to cover the whole blocks range)
3. Create combined indexes from those new blocks with `fireeth start combined-index-builder`
   (you can run multiple commands in parallel to fill the block range)
4. When your merged-blocks have been upgraded and the one-block-files are being produced by the new reader, launch a merger
5. When the reader, merger and combined-index-builder caught up to live, you can launch the relayer(s), firehose(s)
6. When the firehoses are ready, you can now switch traffic to them.

## v1.1.0

### Added

* Added 'SendAllBlockHeaders' param to CombinedFilter transform when we want to prevent skipping blocks but still want to filter out trxs.

### Changed

* Reduced how many times `reader read statistics` is displayed down to each 30s (previously each 5s) (and re-wrote log to `reader node statistics`).

### Fixed

* Fix `fireeth tools download-blocks-from-firehose` tool that was not working anymore.
* Simplify `forkablehub` startup performance cases.
* Fix relayer detection of a hole in stream blocks (restart on unrecoverable issue).
* Fix possible panic in hub when calls to one-block store are timing out.
* Fix merger slow one-block-file deletions when there are more than 10000 of them.

## v1.0.0

### BREAKING CHANGES

#### Project rename

* The binary name has changed from `sfeth` to `fireeth` (aligned with <https://firehose.streamingfast.io/references/naming-conventions>)
* The repo name has changed from `sf-ethereum` to `firehose-ethereum`

#### Ethereum V2 blocks (with fh2-instrumented nodes)

* **This will require reprocessing the chain to produce new blocks**
* Protobuf Block model is now tagged `sf.ethereum.type.v2` and contains the following improvements:
  * Fixed Gas Price on dynamic transactions (post-London-fork on ethereum mainnet, EIP-1559)
  * Added "Total Ordering" concept, 'Ordinal' field on all events within a block (trx begin/end, call, log, balance change, etc.)
  * Added TotalDifficulty field to ethereum blocks
  * Fixed wrong transaction status for contract deployments that fail due to out of gas on pre-Homestead transactions (aligned with status reported by chain: SUCCESS -- even if no contract code is set)
  * Added more instrumentation around AccessList and DynamicFee transaction, removed some elements that were useless or could not be derived from other elements in the structure, ex: gasEvents
  * Added support for finalized block numbers (moved outside the proto-ethereum block, to firehose bstream v2 block)
* There are *no more "forked blocks"* in the merged-blocks bundles:
  * The merged-blocks are therefore produced only after finality passed (before The Merge, this means after 200 confirmations).
  * One-block-files close to HEAD stay in the one-blocks-store for longer
  * The blocks that do not make it in the merged-blocks (forked out because of a re-org) are uploaded to another store (common-forked-blocks-store-url) and kept there for a while (to allow resolving cursors)

#### Firehose V2 Protocol

* **This will require changes in most firehose clients**
* A compatibility layer has been added to still support `sf.firehose.v1.Stream/Blocks` but only for specific values for 'ForkSteps' in request: 'irreversible' or 'new+undo'
* The Firehose Blocks protocol is now under `sf.firehose.v2` (bumped from `sf.firehose.v1`).
  * Step type `IRREVERSIBLE` renamed to `FINAL`
  * `Blocks` request now only allows 2 modes regarding steps: `NEW,UNDO` and `FINAL` (gated by the `final_blocks_only` boolean flag)
  * Blocks that are sent out can have the combined step `NEW+FINAL` to prevent sending the same blocks over and over if they are already final

#### Block Indexes

* Removed the Irreversible indices completely (because the merged-blocks only contain final blocks now)
* Deprecated the "Call" and "log" indices (`xxxxxxxxxx.yyy.calladdrsig.idx` and `xxxxxxxxxx.yyy.logaddrsig.idx`), now replaced by "combined" index
* Moved out the `sfeth tools generate-...` command to a new app that can be launched with `sfeth start generate-combined-index[,...]`

#### Flags and environment variables

* All config via environment variables that started with `SFETH_` now starts with `FIREETH_`
* All logs now output on *stderr* instead of *stdout* like previously
* Changed `config-file` default from `./sf.yaml` to `""`, preventing failure without this flag.
* Renamed `common-blocks-store-url` to `common-merged-blocks-store-url`
* Renamed `common-oneblock-store-url` to `common-one-block-store-url` *now used by firehose and relayer apps*
* Renamed `common-blockstream-addr` to `common-live-blocks-addr`
* Renamed the `mindreader` application to `reader`
* Renamed all the `mindreader-node-*` flags to `reader-node-*`
* Added `common-forked-blocks-store-url` flag *used by merger and firehose*
* Changed `--log-to-file` default from `true` to `false`
* Changed default verbosity level: now all loggers are `INFO` (instead of having most of them to `WARN`). `-v` will now activate all `DEBUG` logs
* Removed `common-block-index-sizes`, `common-index-store-url`
* Removed `merger-state-file`, `merger-next-exclusive-highest-block-limit`, `merger-max-one-block-operations-batch-size`, `merger-one-block-deletion-threads`, `merger-writers-leeway`
* Added `merger-stop-block`, `merger-prune-forked-blocks-after`, `merger-time-between-store-pruning`
* Removed `mindreader-node-start-block-num`, `mindreader-node-wait-upload-complete-on-shutdown`, `mindreader-node-merge-and-store-directly`, `mindreader-node-merge-threshold-block-age`
* Removed `firehose-block-index-sizes`,`firehose-block-index-sizes`, `firehose-irreversible-blocks-index-bundle-sizes`, `firehose-irreversible-blocks-index-url`, `firehose-realtime-tolerance`
* Removed `relayer-buffer-size`, `relayer-merger-addr`, `relayer-min-start-offset`

### MIGRATION

#### Clients

* If you depend on the proto file, update `import "sf/ethereum/type/v1/type.proto"` to `import "sf/ethereum/type/v2/type.proto"`
* If you depend on the proto file, update all occurrences of `sf.ethereum.type.v1.<Something>` to `sf.ethereum.type.v2.<Something>`
* If you depend on `sf-ethereum/types` as a library, update all occurrences of `github.com/streamingfast/firehose-ethereum/types/pb/sf/ethereum/type/v1` to `github.com/streamingfast/firehose-ethereum/types/pb/sf/ethereum/type/v2`.

### Server-side

#### Deployment

* The `reader` requires Firehose-instrumented Geth binary with instrumentation version *2.x* (tagged `fh2`)
* Because of the changes in the ethereum block protocol, an existing deployment cannot be migrated in-place.
* You must deploy firehose-ethereum v1.0.0 on a new environment (without any prior block or index data)
* You can put this new deployment behind a GRPC load-balancer that routes `/sf.firehose.v2.Stream/*` and `/sf.firehose.v1.Stream/*` to your different versions.
* Go through the list of changed "Flags and environment variables" and adjust your deployment accordingly.
  * Determine a (shared) location for your `forked-blocks`.
  * Make sure that you set the `one-block-store` and `forked-blocks-store` correctly on all the apps that now require it.
  * Add the `generate-combined-index` app to your new deployment instead of the `tools` command for call/logs indices.
* If you want to reprocess blocks in batches while you set up a "live" deployment:
  * run your reader node from prior data (ex: from a snapshot)
  * use the `--common-first-streamable-block` flag to a 100-block-aligned boundary right after where this snapshot starts (use this flag on all apps)
  * perform batch merged-blocks reprocessing jobs
  * when all the blocks are present, set the `common-first-streamable-block` flag to 0 on your deployment to serve the whole range

#### Producing merged-blocks in batch

* The `reader` requires Firehose-instrumented Geth binary with instrumentation version *2.x* (tagged `fh2`)
* The `reader` *does NOT merge block files directly anymore*: you need to run it alongside a `merger`:
  * determine a `start` and `stop` block for your reprocessing job, aligned on a 100-blocks boundary right after your Geth data snapshot
  * set `--common-first-streamable-block` to your start-block
  * set `--merger-stop-block` to your stop-block
  * set `--common-one-block-store-url` to a local folder accessible to both `merger` and `mindreader` apps
  * set `--common-merged-blocks-store-url` to the final (ex: remote) folder where you will store your merged-blocks
  * run both apps like this `fireeth start reader,merger --...`
* You can run as many batch jobs like this as you like in parallel to produce the merged-blocks, as long as you have data snapshots for Geth that start at this point

#### Producing combined block indices in batch

* Run batch jobs like this: `fireeth start generate-combined-index --common-blocks-store-url=/path/to/blocks --common-index-store-url=/path/to/index --combined-index-builder-index-size=10000 --combined-index-builder-start-block=0 [--combined-index-builder-stop-block=10000] --combined-index-builder-grpc-listen-addr=:9000`

### Other (non-breaking) changes

#### Added tools and apps

* Added `tools firehose-client` command with filter/index options
* Added `tools normalize-merged-blocks` command to remove forked blocks from merged-blocks files (cannot transform ethereum blocks V1 into V2 because some fields are missing in V1)
* Added substreams server support in firehose app (*alpha*) through `--substreams-enabled` flag

#### Various

* The firehose GRPC endpoint now supports requests that are compressed using `gzip` or `zstd`
* The merger does not expose `PreMergedBlocks` endpoint over GRPC anymore, only HealthCheck. (relayer does not need to talk to it)
* Automatically setting the flag `--firehose-genesis-file` on `reader` nodes if their `reader-node-bootstrap-data-url` config value is sets to a `genesis.json` file.
* Note to other Firehose implementors: we changed all command line flags to fit the required/optional format referred to here: <https://en.wikipedia.org/wiki/Usage_message>
* Added prometheus boolean metric to all apps called 'ready' with label 'app' (firehose, merger, mindreader-node, node, relayer, combined-index-builder)

## v0.10.2

* Removed `firehose-blocks-store-urls` flag (feature for using multiple stores now deprecated -> causes confusion and issues with block-caching), use `common-blocks-sture-url` instead.

## v0.10.2

* Fixed problem using S3 provider where the S3 API returns empty filename (we ignore at the consuming time when we receive an empty filename result).

## v0.10.1

* Fixed an issue where the merger could panic on a new deployment

## v0.10.0

* Fixed an issue where the `merger` would get stuck when too many (more than 2000) one-block-files were lying around, with block numbers below the current bundle high boundary.

## v0.10.0-rc.5

#### Changed

* Renamed common `atm` 4 flags to `blocks-cache`:
  `--common-blocks-cache-{enabled|dir|max-recent-entry-bytes|max-entry-by-age-bytes}`

#### Fixed

* Fixed `tools check merged-blocks` block hole detection behavior on missing ranges (bumped `sf-tools`)
* Fixed a deadlock issue related to s3 storage error handling (bumped `dstore`)

#### Added

* Added `tools download-from-firehose` command to fetch blocks and save them as merged-blocks files locally.
* Added `cloud-gcp://` auth module (bumped `dauth`)

## v0.10.0-rc.4

#### Added

* substreams-alpha client
* gke-pvc-snapshot backup module

#### Fixed

* Fixed a potential 'panic' in `merger` on a new chain

## v0.10.0

#### Fixed

* Fixed an issue where the `merger` would get stuck when too many (more than 2000) one-block-files were lying around, with block numbers below the current bundle high boundary.

## v0.10.0-rc.5

### Changed

* Renamed common `atm` 4 flags to `blocks-cache`:
  `--common-blocks-cache-{enabled|dir|max-recent-entry-bytes|max-entry-by-age-bytes}`

#### Fixed

* Fixed `tools check merged-blocks` block hole detection behavior on missing ranges (bumped `sf-tools`)

#### Added

* Added `tools download-from-firehose` command to fetch blocks and save them as merged-blocks files locally.
* Added `cloud-gcp://` auth module (bumped `dauth`)

## v0.10.0-rc.4

### Changed

* The default text `encoder` use to encode log entries now emits the level when coloring is disabled.
* Default value for flag `--mindreader-node-enforce-peers` is now `""`, this has been changed because the default value was useful only in development when running a local `node-manager` as either the miner or a peering node.

## v0.10.0-rc.1

#### Added

* Added block data file caching (called `ATM`), this is to reduce the memory usage of component keeping block objects in memory.
* Added transforms: LogFilter, MultiLogFilter, CallToFilter, MultiCallToFilter to only return transaction traces that match logs or called addresses.
* Added support for irreversibility indexes in firehose to prevent replaying reorgs when streaming old blocks.
* Added support for log and call indexes to skip old blocks that do not match any transform filter.

### Changed

* Updated all Firehose stack direct dependencies.
* Updated confusing flag behavior for `--common-system-shutdown-signal-delay` and its interaction with `gRPC` connection draining in `firehose` component sometimes preventing it from shutting down.
* Reporting an error is if flag `merge-threshold-block-age` is way too low (< 30s).

#### Removed

* Removed some old components that are not required by Firehose stack directly, the repository is as lean as it ca now.

#### Fixed

* Fixed Firehose gRPC listening address over plain text.
* Fixed automatic merging of files within the `mindreader` is much more robust then before.
