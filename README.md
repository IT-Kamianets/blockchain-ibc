# blockchain-ibc

IBC between chains of the
[IT Kamianets Chain Framework](https://chain.itkamianets.com): the names of
tokens that cross chains, and the relayer configuration for two chains from
their `chain.yaml`.

Chains scaffolded by Ignite v30 already wire ibc-go v11 and its transfer module
(ICS-20), so a chain needs no IBC code of its own. Tokens of
[blockchain-token](https://github.com/IT-Kamianets/blockchain-token) are bank
coins and cross chains without changes. What chains still need is in this
repository:

| Package | |
|---|---|
| `ibcdenom` | The `ibc/<hash>` denom a token gets on another chain, its trace, its origin. No dependency on ibc-go, for clients, explorers and tools. |
| `hermes` | The config of the [Hermes](https://github.com/informalsystems/hermes) relayer for two chains, from their chain specs. |
| `cmd/blockchain-ibc` | The same as a command line tool. |

```
go get github.com/IT-Kamianets/blockchain-ibc
```

## Token names across chains

```go
import "github.com/IT-Kamianets/blockchain-ibc/ibcdenom"

// What factory/demo1.../points is called on chain B after it arrives on B's channel-0:
ibcdenom.ViaTransfer("factory/demo1.../points", "channel-0")   // ibc/73C3DC98...

ibcdenom.FromPath("transfer/channel-0/uatom")                  // ibc/27394FB0...
base, hops := ibcdenom.Trace("transfer/channel-3/transfer/channel-0/udemo")
// base "udemo", hops [{transfer channel-3} {transfer channel-0}]
ibcdenom.IsIBC("ibc/27394F...")                                 // true
ibcdenom.Hash("ibc/27394f...")                                  // upper case hex
```

The denom is `ibc/` and the upper case hex SHA-256 of the full trace path
(ICS-20). `Trace` reads paths the way ibc-go v11 does: pairs of segments are hops
while the second one is a channel (`channel-N`) or client identifier. The e2e
tests check `ibcdenom` against ibc-go itself for many kinds of paths.

## Relayer config

```
blockchain-ibc hermes \
  -a chain-a/chain.yaml -a-rpc http://127.0.0.1:26657 -a-grpc http://127.0.0.1:9090 \
  -b chain-b/chain.yaml -b-rpc http://127.0.0.1:26667 -b-grpc http://127.0.0.1:9092 \
  -o hermes.toml
```

It writes one `[[chains]]` entry per chain with the chain ID, the address prefix
and the gas price denom from the spec, the WebSocket event source next to the
RPC, a trusting period of two thirds of the spec's `staking.unbonding_time` (two
weeks without it), and `compat_mode = '0.38'`: Hermes v1.13 does not know
CometBFT v0.40, which speaks the 0.38 RPC dialect. Then:

```
hermes --config hermes.toml keys add --chain demo-a-1 --mnemonic-file relayer-a.txt
hermes --config hermes.toml keys add --chain demo-b-1 --mnemonic-file relayer-b.txt
hermes --config hermes.toml create channel --a-chain demo-a-1 --b-chain demo-b-1 \
  --a-port transfer --b-port transfer --new-client-connection --yes
hermes --config hermes.toml start
```

The relayer accounts need native coins on both chains for fees. Flags:
`-a-network`/`-b-network` for a testnet of the spec, `-key`, `-gas-price`,
`-compat-mode`. In Go: `hermes.FromSpec(spec, endpoints, options)` and
`hermes.Config(chainA, chainB)`.

## Sending a token

```
demod tx ibc-transfer transfer transfer channel-0 demo1receiver... 100factory/demo1.../points --from alice
blockchain-ibc denom transfer/channel-0/factory/demo1.../points   # its name on the other chain
```

## Tests

- `go test ./...`: the denom rules and the Hermes config (parsed back as TOML).
- `cd e2e && go test ./...`: two chains in one process with ibc-go's test
  framework (real light clients, connection, channel and packet relay). A token
  named like a blockchain-token denom crosses from chain A to chain B, arrives
  under the denom `ibcdenom` computes, and comes back. The e2e module uses
  `github.com/lfdt-ibc/ibc-go/v11` v11.2.1-rc.2, the new home of ibc-go: its test
  app is the first that builds with Cosmos SDK v0.55. Only the tests use it.

The generated Hermes config is checked as TOML with the values Hermes reads; a run
of Hermes itself between two local chains is the next step.

## Install the command line tool

Download it from the [releases](https://github.com/IT-Kamianets/blockchain-ibc/releases)
for Linux, macOS or Windows and check `checksums.txt`, or
`go build ./cmd/blockchain-ibc` in a clone.

## License

MIT
