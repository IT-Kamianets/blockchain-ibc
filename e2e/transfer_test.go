package e2e_test

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	transfertypes "github.com/lfdt-ibc/ibc-go/v11/modules/apps/transfer/types"
	clienttypes "github.com/lfdt-ibc/ibc-go/v11/modules/core/02-client/types"
	ibctesting "github.com/lfdt-ibc/ibc-go/v11/testing"

	"github.com/IT-Kamianets/blockchain-ibc/ibcdenom"
)

// Two chains in one process, connected by ibc-go's own test framework: real
// light clients, connection, channel and packet relay. A token named the way
// blockchain-token names denoms crosses from A to B and back, and the denom
// on B is the one ibcdenom computes.
func TestFactoryTokenCrossesTwoChains(t *testing.T) {
	coord := ibctesting.NewCoordinator(t, 2)
	chainA := coord.GetChain(ibctesting.GetChainID(1))
	chainB := coord.GetChain(ibctesting.GetChainID(2))

	path := ibctesting.NewTransferPath(chainA, chainB)
	path.Setup()

	sender := chainA.SenderAccount.GetAddress()
	receiver := chainB.SenderAccount.GetAddress()
	base := "factory/" + sender.String() + "/points"

	// Mint the token on chain A, as blockchain-token would.
	appA := chainA.GetSimApp()
	minted := sdk.NewCoins(sdk.NewInt64Coin(base, 1000))
	if err := appA.BankKeeper.MintCoins(chainA.GetContext(), minttypes.ModuleName, minted); err != nil {
		t.Fatal(err)
	}
	if err := appA.BankKeeper.SendCoinsFromModuleToAccount(chainA.GetContext(), minttypes.ModuleName, sender, minted); err != nil {
		t.Fatal(err)
	}
	coord.CommitBlock(chainA)

	// A -> B
	timeout := clienttypes.NewHeight(1, 1000)
	msg := transfertypes.NewMsgTransfer(path.EndpointA.ChannelConfig.PortID, path.EndpointA.ChannelID,
		sdk.NewInt64Coin(base, 300), sender.String(), receiver.String(), timeout, 0, "")
	res, err := chainA.SendMsgs(msg)
	if err != nil {
		t.Fatal(err)
	}
	packet, err := ibctesting.ParseV1PacketFromEvents(res.Events)
	if err != nil {
		t.Fatal(err)
	}
	if err := path.RelayPacket(packet); err != nil {
		t.Fatal(err)
	}

	onB := ibcdenom.ViaTransfer(base, path.EndpointB.ChannelID)
	appB := chainB.GetSimApp()
	if got := appB.BankKeeper.GetBalance(chainB.GetContext(), receiver, onB); !got.Amount.Equal(sdkmath.NewInt(300)) {
		t.Fatalf("chain B balance of %s: %s; all balances %s", onB, got, appB.BankKeeper.GetAllBalances(chainB.GetContext(), receiver))
	}
	if got := ibcdenom.FromPath("transfer/" + path.EndpointB.ChannelID + "/" + base); got != onB {
		t.Fatalf("FromPath %s != ViaTransfer %s", got, onB)
	}

	// Chain B's transfer module records the same trace that ibcdenom reads.
	hash, err := ibcdenom.Hash(onB)
	if err != nil {
		t.Fatal(err)
	}
	hexHash, err := transfertypes.ParseHexHash(hash)
	if err != nil {
		t.Fatal(err)
	}
	denom, found := appB.TransferKeeper.GetDenom(chainB.GetContext(), hexHash)
	if !found {
		t.Fatalf("chain B has no denom for %s", onB)
	}
	tb, hops := ibcdenom.Trace(denom.Path())
	if tb != base || len(hops) != 1 || hops[0].Channel != path.EndpointB.ChannelID {
		t.Fatalf("trace on chain B %s %v", tb, hops)
	}

	// B -> A: the token comes home under its original name.
	back := transfertypes.NewMsgTransfer(path.EndpointB.ChannelConfig.PortID, path.EndpointB.ChannelID,
		sdk.NewInt64Coin(onB, 100), receiver.String(), sender.String(), timeout, 0, "")
	res, err = chainB.SendMsgs(back)
	if err != nil {
		t.Fatal(err)
	}
	packet, err = ibctesting.ParseV1PacketFromEvents(res.Events)
	if err != nil {
		t.Fatal(err)
	}
	if err := path.RelayPacket(packet); err != nil {
		t.Fatal(err)
	}
	if got := appA.BankKeeper.GetBalance(chainA.GetContext(), sender, base); !got.Amount.Equal(sdkmath.NewInt(800)) {
		t.Fatalf("chain A balance after the return: %s", got)
	}
	if got := appB.BankKeeper.GetBalance(chainB.GetContext(), receiver, onB); !got.Amount.Equal(sdkmath.NewInt(200)) {
		t.Fatalf("chain B balance after the return: %s", got)
	}
	escrow := transfertypes.GetEscrowAddress(path.EndpointA.ChannelConfig.PortID, path.EndpointA.ChannelID)
	if got := appA.BankKeeper.GetBalance(chainA.GetContext(), escrow, base); !got.Amount.Equal(sdkmath.NewInt(200)) {
		t.Fatalf("escrow on chain A holds %s, want the 200 still on chain B", got)
	}
}
