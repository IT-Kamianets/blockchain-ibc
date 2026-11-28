// Command blockchain-ibc prepares IBC between chains of the IT Kamianets
// Chain Framework: the Hermes relayer config from two chain specs, and the
// ibc/<hash> names of tokens that cross channels.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/IT-Kamianets/blockchain-chain/spec"

	"github.com/IT-Kamianets/blockchain-ibc/hermes"
	"github.com/IT-Kamianets/blockchain-ibc/ibcdenom"
)

// Version is set at build time.
var Version = "dev"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const usage = `blockchain-ibc prepares IBC between chains of the IT Kamianets Chain Framework.

Commands:
  hermes    write the Hermes relayer config for two chains from their chain.yaml
  denom     print the ibc/<hash> denom of a token path, such as transfer/channel-0/udemo
  version   print the version

Run blockchain-ibc <command> -h for its flags.
`

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errOut, usage)
		return 2
	}
	switch args[0] {
	case "hermes":
		return runHermes(args[1:], out, errOut)
	case "denom":
		return runDenom(args[1:], out, errOut)
	case "version":
		fmt.Fprintln(out, Version)
		return 0
	case "-h", "--help", "help":
		fmt.Fprint(out, usage)
		return 0
	default:
		fmt.Fprintf(errOut, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

func runHermes(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("hermes", flag.ContinueOnError)
	fs.SetOutput(errOut)
	aSpec := fs.String("a", "", "chain.yaml of the first chain")
	aRPC := fs.String("a-rpc", "http://127.0.0.1:26657", "CometBFT RPC of the first chain")
	aGRPC := fs.String("a-grpc", "http://127.0.0.1:9090", "gRPC of the first chain")
	aNet := fs.String("a-network", "", "network of the first spec (default local)")
	bSpec := fs.String("b", "", "chain.yaml of the second chain")
	bRPC := fs.String("b-rpc", "http://127.0.0.1:26667", "CometBFT RPC of the second chain")
	bGRPC := fs.String("b-grpc", "http://127.0.0.1:9092", "gRPC of the second chain")
	bNet := fs.String("b-network", "", "network of the second spec (default local)")
	key := fs.String("key", "relayer", "relayer key name in the Hermes keyring")
	gas := fs.String("gas-price", "0.025", "gas price in each chain's native coin")
	compat := fs.String("compat-mode", "0.38", "CometBFT RPC dialect for Hermes")
	o := fs.String("o", "", "file to write (default: standard output)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *aSpec == "" || *bSpec == "" {
		fmt.Fprintln(errOut, "hermes: -a and -b are required")
		return 2
	}
	build := func(path string, ep hermes.Endpoints, network string) (hermes.Chain, error) {
		s, err := spec.Load(path)
		if err != nil {
			return hermes.Chain{}, err
		}
		return hermes.FromSpec(s, ep, hermes.Options{Network: network, KeyName: *key, GasPrice: *gas, CompatMode: *compat})
	}
	a, err := build(*aSpec, hermes.Endpoints{RPC: *aRPC, GRPC: *aGRPC}, *aNet)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	b, err := build(*bSpec, hermes.Endpoints{RPC: *bRPC, GRPC: *bGRPC}, *bNet)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	cfg, err := hermes.Config(a, b)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if *o == "" {
		fmt.Fprint(out, cfg)
	} else {
		if err := os.WriteFile(*o, []byte(cfg), 0o644); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fmt.Fprintf(out, "wrote      %s\n", *o)
	}
	fmt.Fprintf(errOut, "next       hermes --config <file> keys add --chain %s --mnemonic-file ...\n", a.ID)
	fmt.Fprintf(errOut, "next       hermes --config <file> keys add --chain %s --mnemonic-file ...\n", b.ID)
	fmt.Fprintf(errOut, "next       %s\n", hermes.ChannelCommand(a, b))
	return 0
}

func runDenom(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("denom", flag.ContinueOnError)
	fs.SetOutput(errOut)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(errOut, "denom: give one path, such as transfer/channel-0/factory/demo1.../points")
		return 2
	}
	path := fs.Arg(0)
	base, hops := ibcdenom.Trace(path)
	if len(hops) == 0 {
		fmt.Fprintf(out, "%s is native: it has no hops\n", base)
		return 0
	}
	var trace []string
	for _, h := range hops {
		trace = append(trace, h.Port+"/"+h.Channel)
	}
	fmt.Fprintf(out, "denom      %s\nbase       %s\nhops       %s\n", ibcdenom.FromPath(path), base, strings.Join(trace, " <- "))
	return 0
}
