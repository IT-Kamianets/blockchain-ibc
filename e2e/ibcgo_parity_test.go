package e2e_test

import (
	"testing"

	transfertypes "github.com/lfdt-ibc/ibc-go/v11/modules/apps/transfer/types"

	"github.com/IT-Kamianets/blockchain-ibc/ibcdenom"
)

// ibcdenom has no dependency on ibc-go; it must give exactly what ibc-go
// gives for every kind of path.
func TestIBCDenomMatchesIBCGo(t *testing.T) {
	paths := []string{
		"udemo",
		"factory/demo1abc/points",
		"transfer/channel-0/udemo",
		"transfer/channel-0/factory/demo1abc/points",
		"transfer/channel-12/transfer/channel-3/uatom",
		"transfer/07-tendermint-0/udemo",
		"transfer/09-localhost/udemo",
		"transfer/channel-0/gamm/pool/1",
		"transfer/notachannel/udemo",
		"port/channel-1",
		"transfer/channel-0",
		"a/b/c/d",
		"transfer/channel-99999999999999999999/udemo",
		"transfer/channel-18446744073709551615/udemo",
		"transfer/-tendermint-1/udemo",
	}
	for _, p := range paths {
		want := transfertypes.ExtractDenomFromPath(p)
		base, hops := ibcdenom.Trace(p)
		if base != want.Base || len(hops) != len(want.Trace) {
			t.Errorf("%s: Trace = %q %v, ibc-go = %q %v", p, base, hops, want.Base, want.Trace)
			continue
		}
		for i, h := range want.Trace {
			if hops[i].Port != h.PortId || hops[i].Channel != h.ChannelId {
				t.Errorf("%s: hop %d = %v, ibc-go %v", p, i, hops[i], h)
			}
		}
		if got := ibcdenom.FromPath(p); got != want.IBCDenom() {
			t.Errorf("%s: FromPath = %s, ibc-go = %s", p, got, want.IBCDenom())
		}
	}
}
