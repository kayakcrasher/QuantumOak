package treasury

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

type Bank interface {
	GetBalance(
		context.Context,
		sdk.AccAddress,
		string,
	) sdk.Coin

	GetSupply(context.Context, string) sdk.Coin

	SendCoinsFromModuleToModule(
		context.Context,
		string,
		string,
		sdk.Coins,
	) error
}

func RouteFees(ctx sdk.Context, bank Bank) error {
	cached, commit := ctx.CacheContext()

	denom := monetary.BaseDenom
	collector := authtypes.NewModuleAddress(
		authtypes.FeeCollectorName,
	)

	amount := bank.GetBalance(
		cached, collector, denom,
	).Amount

	split, err := txpolicy.SplitFees(amount)
	if err != nil {
		return err
	}

	if amount.IsZero() {
		return nil
	}

	supply := bank.GetSupply(cached, denom).Amount

	routes := []struct {
		module string
		amount sdkmath.Int
	}{
		{ConsensusModule, split.Consensus},
		{FoundationModule, split.Foundation},
		{GroveModule, split.Grove},
	}

	for _, route := range routes {
		if route.amount.IsZero() {
			continue
		}

		coins := sdk.NewCoins(
			sdk.NewCoin(denom, route.amount),
		)

		if err := bank.SendCoinsFromModuleToModule(
			cached,
			authtypes.FeeCollectorName,
			route.module,
			coins,
		); err != nil {
			return err
		}
	}

	remaining := bank.GetBalance(
		cached, collector, denom,
	).Amount

	if !remaining.IsZero() {
		return fmt.Errorf("fee collector not settled")
	}

	actual := bank.GetSupply(cached, denom).Amount

	if !actual.Equal(supply) {
		return fmt.Errorf("fee routing changed supply")
	}

	cached.EventManager().EmitEvent(
		sdk.NewEvent(
			"qoak_fee_routing",
			sdk.NewAttribute(
				"consensus", split.Consensus.String(),
			),
			sdk.NewAttribute(
				"foundation", split.Foundation.String(),
			),
			sdk.NewAttribute(
				"grove", split.Grove.String(),
			),
		),
	)

	commit()
	return nil
}
