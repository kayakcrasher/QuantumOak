package principal

import (
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func (k Keeper) InitGenesis(
	ctx sdk.Context,
	balances []banktypes.Balance,
) error {
	cached, commit := ctx.CacheContext()

	initialized, err := k.Initialized(cached)
	if err != nil {
		return err
	}

	if initialized {
		return errors.New(
			"principal genesis already initialized",
		)
	}

	if len(balances) == 0 {
		return errors.New("empty principal genesis")
	}

	kv := k.store.OpenKVStore(cached)
	total := sdkmath.ZeroInt()

	for _, entry := range balances {
		addr, err := sdk.AccAddressFromBech32(
			entry.Address,
		)
		if err != nil {
			return err
		}

		if addr.String() != entry.Address {
			return errors.New("noncanonical address")
		}

		if err := entry.Coins.Validate(); err != nil {
			return err
		}

		if len(entry.Coins) != 1 ||
			entry.Coins[0].Denom != monetary.BaseDenom {
			return errors.New("invalid genesis denomination")
		}

		amount := entry.Coins.AmountOf(
			monetary.BaseDenom,
		)

		if !amount.IsPositive() {
			return errors.New(
				"invalid genesis principal",
			)
		}

		key := accountKey(entry.Address)

		exists, err := kv.Has(key)
		if err != nil {
			return err
		}

		if exists {
			return errors.New(
				"duplicate principal account",
			)
		}

		total, err = total.SafeAdd(amount)
		if err != nil {
			return err
		}

		if total.GT(monetary.GenesisSupply()) {
			return errors.New(
				"principal exceeds genesis ceiling",
			)
		}

		if err := kv.Set(
			key,
			[]byte(amount.String()),
		); err != nil {
			return err
		}
	}

	if err := kv.Set(
		[]byte("genesis/total"),
		[]byte(total.String()),
	); err != nil {
		return err
	}

	commit()
	return nil
}
