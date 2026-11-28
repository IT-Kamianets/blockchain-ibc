// Package ibcdenom names tokens that travel between chains over IBC transfer
// (ICS-20): ibc/ followed by the upper case hex SHA-256 of the full trace
// path, such as ibc/27394F...  for "transfer/channel-0/uatom".
//
// It has no dependency on ibc-go, so clients, explorers and tools can use it
// without pulling in a chain. The trace parsing follows ibc-go v11
// (ExtractDenomFromPath) exactly, and the e2e module of this repository checks
// both against ibc-go and a real transfer between two chains.
package ibcdenom

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TransferPort is the port of the IBC transfer module.
const TransferPort = "transfer"

// Hop is one channel a token crossed: the port and channel on the receiving
// chain.
type Hop struct {
	Port    string
	Channel string
}

// String is "port/channel".
func (h Hop) String() string { return h.Port + "/" + h.Channel }

// Path joins hops, outermost first, and the base denom into the full trace
// path, such as "transfer/channel-0/udemo".
func Path(base string, hops ...Hop) string {
	if len(hops) == 0 {
		return base
	}
	parts := make([]string, 0, len(hops)+1)
	for _, h := range hops {
		parts = append(parts, h.String())
	}
	return strings.Join(append(parts, base), "/")
}

// IBCDenom returns the denom a token gets on the receiving chain after it
// crosses the given hops, outermost first. Without hops it returns base
// unchanged: the token is native there.
func IBCDenom(base string, hops ...Hop) string {
	if len(hops) == 0 {
		return base
	}
	return hashOf(Path(base, hops...))
}

// ViaTransfer is IBCDenom for one hop through the transfer port: what a token
// from the counterparty is called after it arrives on channel.
func ViaTransfer(base, channel string) string {
	return IBCDenom(base, Hop{Port: TransferPort, Channel: channel})
}

// FromPath returns the denom of a full trace path: ibc/<hash> when the path
// has hops, the path itself when it is a native denom.
func FromPath(path string) string {
	base, hops := Trace(path)
	return IBCDenom(base, hops...)
}

func hashOf(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "ibc/" + strings.ToUpper(hex.EncodeToString(sum[:]))
}

var (
	channelIDRe = regexp.MustCompile(`^channel-[0-9]{1,20}$`)
	clientIDRe  = regexp.MustCompile(`^\w+([\w-]+\w)?-[0-9]{1,20}$`)
)

// localhostClientID is the sentinel client of ibc-go.
const localhostClientID = "09-localhost"

func validChannelID(id string) bool {
	if !channelIDRe.MatchString(id) {
		return false
	}
	_, err := strconv.ParseUint(strings.TrimPrefix(id, "channel-"), 10, 64)
	return err == nil
}

func validClientID(id string) bool {
	if id == localhostClientID {
		return true
	}
	if !clientIDRe.MatchString(id) {
		return false
	}
	i := strings.LastIndex(id, "-")
	if strings.TrimSpace(id[:i]) == "" {
		return false
	}
	_, err := strconv.ParseUint(id[i+1:], 10, 64)
	return err == nil
}

// Trace splits a full path such as "transfer/channel-0/factory/demo1.../points"
// into its base denom and hops, the way ibc-go does: pairs of segments are
// hops while the second one is a channel or client identifier.
func Trace(path string) (base string, hops []Hop) {
	parts := strings.Split(path, "/")
	if len(parts) == 1 {
		return path, nil
	}
	n := len(parts)
	var rest []string
	for i := 0; i < n; i += 2 {
		if i < n-1 && n > 2 && (validChannelID(parts[i+1]) || validClientID(parts[i+1])) {
			hops = append(hops, Hop{Port: parts[i], Channel: parts[i+1]})
		} else {
			rest = parts[i:]
			break
		}
	}
	return strings.Join(rest, "/"), hops
}

// IsIBC reports whether a denom is a token from another chain (ibc/<hash>).
func IsIBC(denom string) bool {
	return strings.HasPrefix(denom, "ibc/")
}

// Hash returns the hash part of an ibc/<hash> denom, upper case hex. It
// accepts lower case input, as ibc-go does.
func Hash(denom string) (string, error) {
	if !IsIBC(denom) {
		return "", fmt.Errorf("ibcdenom: %q is not an ibc/<hash> denom", denom)
	}
	h := strings.TrimPrefix(denom, "ibc/")
	bz, err := hex.DecodeString(h)
	if err != nil || len(bz) != sha256.Size {
		return "", fmt.Errorf("ibcdenom: %q does not hold a SHA-256 hash in hex", denom)
	}
	return strings.ToUpper(h), nil
}
