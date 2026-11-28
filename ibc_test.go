package ibc_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IT-Kamianets/blockchain-chain/spec"
	"github.com/pelletier/go-toml/v2"

	"github.com/IT-Kamianets/blockchain-ibc/hermes"
	"github.com/IT-Kamianets/blockchain-ibc/ibcdenom"
)

func TestIBCDenomMatchesTheICS20Hash(t *testing.T) {
	// ICS-20: ibc/ + upper case hex of SHA-256 of the full trace path.
	path := "transfer/channel-0/factory/demo1abc/points"
	sum := sha256.Sum256([]byte(path))
	want := "ibc/" + strings.ToUpper(hex.EncodeToString(sum[:]))

	if got := ibcdenom.ViaTransfer("factory/demo1abc/points", "channel-0"); got != want {
		t.Fatalf("ViaTransfer = %s, want %s", got, want)
	}
	if got := ibcdenom.FromPath(path); got != want {
		t.Fatalf("FromPath = %s, want %s", got, want)
	}
	if got := ibcdenom.IBCDenom("udemo"); got != "udemo" {
		t.Fatalf("no hops must leave the denom native, got %s", got)
	}
	two := ibcdenom.IBCDenom("udemo", ibcdenom.Hop{Port: "transfer", Channel: "channel-5"}, ibcdenom.Hop{Port: "transfer", Channel: "channel-0"})
	sum2 := sha256.Sum256([]byte("transfer/channel-5/transfer/channel-0/udemo"))
	if two != "ibc/"+strings.ToUpper(hex.EncodeToString(sum2[:])) {
		t.Fatalf("two hops %s", two)
	}
}

func TestTraceAndHash(t *testing.T) {
	base, hops := ibcdenom.Trace("transfer/channel-7/factory/demo1abc/points")
	if base != "factory/demo1abc/points" || len(hops) != 1 || hops[0].Channel != "channel-7" {
		t.Fatalf("trace %s %v", base, hops)
	}
	if base, hops := ibcdenom.Trace("udemo"); base != "udemo" || len(hops) != 0 {
		t.Fatalf("native %s %v", base, hops)
	}
	d := ibcdenom.ViaTransfer("udemo", "channel-0")
	if !ibcdenom.IsIBC(d) || ibcdenom.IsIBC("udemo") {
		t.Fatal("IsIBC")
	}
	h, err := ibcdenom.Hash(d)
	if err != nil || "ibc/"+h != d {
		t.Fatalf("hash %s %v", h, err)
	}
	if _, err := ibcdenom.Hash("udemo"); err == nil {
		t.Fatal("hash of a native denom must fail")
	}
	if _, err := ibcdenom.Hash("ibc/nothex"); err == nil {
		t.Fatal("hash of a malformed denom must fail")
	}
}

const specA = `version: 1
chain: {id: demo-a-1, name: Demo A, prefix: demo}
coin: {name: Demo Coin, symbol: DEMO, display: demo, exponent: 6}
accounts: [{name: alice, balance: "1000"}]
validators: [{name: alice, bonded: "10"}]
modules:
  staking:
    unbonding_time: 1800s
networks:
  testnet: {chain_id: demo-a-test-1, accounts: [{name: founder, address: demo1v4uxzmtsd3jj6en0w4hxgetj944k27fpyyv7z6ew, balance: "10"}], validators: [{name: founder, bonded: "1"}]}
`

const specB = `version: 1
chain: {id: wcoin-local-1, name: Wcoin, prefix: wcoin}
coin: {name: W Coin, symbol: WCOIN, display: wcoin, exponent: 18}
accounts: [{name: alice, balance: "1000"}]
validators: [{name: alice, bonded: "10"}]
`

func load(t *testing.T, text string) *spec.Spec {
	t.Helper()
	p := filepath.Join(t.TempDir(), "chain.yaml")
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := spec.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestHermesConfigFromSpecs(t *testing.T) {
	a, err := hermes.FromSpec(load(t, specA), hermes.Endpoints{RPC: "http://127.0.0.1:26657", GRPC: "http://127.0.0.1:9090"}, hermes.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := hermes.FromSpec(load(t, specB), hermes.Endpoints{RPC: "https://rpc.wcoin.example", GRPC: "https://grpc.wcoin.example:443"}, hermes.Options{KeyName: "ops", GasPrice: "0.0000001"})
	if err != nil {
		t.Fatal(err)
	}
	if a.TrustingPeriod != 20*time.Minute {
		t.Fatalf("trusting period must be 2/3 of the unbonding time, got %s", a.TrustingPeriod)
	}
	if b.TrustingPeriod != hermes.DefaultTrustingPeriod || b.GasDenom != "awcoin" || b.Endpoints.WebSocket != "wss://rpc.wcoin.example/websocket" {
		t.Fatalf("chain b %+v", b)
	}
	cfg, err := hermes.Config(a, b)
	if err != nil {
		t.Fatal(err)
	}

	// The output must be valid TOML with the values Hermes reads.
	var parsed struct {
		Chains []struct {
			ID             string `toml:"id"`
			AccountPrefix  string `toml:"account_prefix"`
			KeyName        string `toml:"key_name"`
			TrustingPeriod string `toml:"trusting_period"`
			CompatMode     string `toml:"compat_mode"`
			GasPrice       struct {
				Price float64 `toml:"price"`
				Denom string  `toml:"denom"`
			} `toml:"gas_price"`
			EventSource struct {
				URL string `toml:"url"`
			} `toml:"event_source"`
		} `toml:"chains"`
	}
	if err := toml.Unmarshal([]byte(cfg), &parsed); err != nil {
		t.Fatalf("config is not valid TOML: %v\n%s", err, cfg)
	}
	if len(parsed.Chains) != 2 {
		t.Fatalf("%d chains", len(parsed.Chains))
	}
	c := parsed.Chains[0]
	if c.ID != "demo-a-1" || c.AccountPrefix != "demo" || c.GasPrice.Denom != "udemo" || c.TrustingPeriod != "1200s" || c.CompatMode != "0.38" || c.EventSource.URL != "ws://127.0.0.1:26657/websocket" {
		t.Fatalf("chain a %+v", c)
	}
	if parsed.Chains[1].KeyName != "ops" || parsed.Chains[1].GasPrice.Price != 0.0000001 {
		t.Fatalf("chain b %+v", parsed.Chains[1])
	}
	if !strings.Contains(hermes.ChannelCommand(a, b), "--a-chain demo-a-1 --b-chain wcoin-local-1") {
		t.Fatal("channel command")
	}

	if _, err := hermes.Config(a); err == nil {
		t.Fatal("one chain is not a relayer config")
	}
	if _, err := hermes.Config(a, a); err == nil {
		t.Fatal("the same chain twice must fail")
	}
	if _, err := hermes.FromSpec(load(t, specA), hermes.Endpoints{RPC: "http://x"}, hermes.Options{}); err == nil {
		t.Fatal("a missing gRPC address must fail")
	}
	if _, err := hermes.FromSpec(load(t, specA), hermes.Endpoints{RPC: "http://x", GRPC: "http://y"}, hermes.Options{GasPrice: "cheap"}); err == nil {
		t.Fatal("a non-numeric gas price must fail")
	}
	tn, err := hermes.FromSpec(load(t, specA), hermes.Endpoints{RPC: "http://x", GRPC: "http://y"}, hermes.Options{Network: "testnet"})
	if err != nil || tn.ID != "demo-a-test-1" {
		t.Fatalf("testnet network %+v %v", tn, err)
	}
}
