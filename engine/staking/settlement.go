package staking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const RewardModule = "qoak_rewards"
const BlockRewardBudget = 128

var settlementKey = []byte("reward/settlement")

type RewardBank interface {
	GetSupply(context.Context, string) sdk.Coin
	MintCoins(context.Context, string, sdk.Coins) error
	SendCoinsFromModuleToAccount(
		context.Context, string, sdk.AccAddress, sdk.Coins,
	) error
}

type SettlementCursor struct {
	Epoch          int64
	After          []byte
	Started        bool
	Stake          sdkmath.Int
	Issuance       sdkmath.Int
	Paid           sdkmath.Int
	ProcessedStake sdkmath.Int
	Pools          map[string]int64
}

func (k Keeper) SettlementState(
	ctx context.Context,
) (SettlementCursor, error) {
	cursor := SettlementCursor{
		Stake:          sdkmath.ZeroInt(),
		Issuance:       sdkmath.ZeroInt(),
		Paid:           sdkmath.ZeroInt(),
		ProcessedStake: sdkmath.ZeroInt(),
	}

	raw, err := k.store.OpenKVStore(ctx).Get(settlementKey)
	if err != nil || raw == nil {
		return cursor, err
	}

	err = json.Unmarshal(raw, &cursor)
	return cursor, err
}

func (k Keeper) AdvanceSettlement(
	ctx sdk.Context,
	bank RewardBank,
) error {
	cached, commit := ctx.CacheContext()
	store := k.store.OpenKVStore(cached)

	cursor, err := k.SettlementState(cached)
	if err != nil {
		return err
	}

	ready, err := k.CompletedAccountabilityEpoch(cached)
	if err != nil {
		return err
	}

	if cursor.Epoch > ready {
		return nil
	}

	if err := k.RequireSettlementReady(
		cached, cursor.Epoch,
	); err != nil {
		return err
	}

	supply := bank.GetSupply(
		cached, monetary.BaseDenom,
	).Amount

	if !cursor.Started {
		network, err := k.NetworkEligibleStake(
			cached, cursor.Epoch,
		)
		if err != nil {
			return err
		}

		issuance, err := monetary.EpochIssuance(
			supply, network.Total, ProtocolRewardBPS,
		)
		if err != nil {
			return err
		}

		cursor.Stake = network.Total
		cursor.Issuance = issuance
		cursor.Pools = make(map[string]int64)

		for _, eligible := range network.Pools {
			pool, found, err := k.GetPool(
				cached, eligible.PoolID,
			)
			if err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("missing reward pool")
			}

			cursor.Pools[pool.ID] = pool.CommissionBPS
		}

		cursor.Started = true
	}

	before := cursor.Paid

	if cursor.Stake.IsPositive() {
		start := []byte("bond/")

		if len(cursor.After) != 0 {
			start = append(
				append([]byte{}, cursor.After...), 0,
			)
		}

		it, err := store.Iterator(start, []byte("bond0"))
		if err != nil {
			return err
		}

		type entry struct {
			key  []byte
			bond Bond
		}

		batch := make([]entry, 0, BlockRewardBudget)

		for it.Valid() && len(batch) < BlockRewardBudget {
			if err := it.Error(); err != nil {
				it.Close()
				return err
			}

			var bond Bond

			if err := json.Unmarshal(it.Value(), &bond); err != nil {
				it.Close()
				return err
			}

			if !bytes.Equal(it.Key(), bondKey(bond.Owner, bond.Nonce)) {
				it.Close()
				return fmt.Errorf("invalid settlement bond")
			}

			batch = append(batch, entry{
				key:  append([]byte{}, it.Key()...),
				bond: bond,
			})

			it.Next()
		}

		more := it.Valid()

		if err := it.Close(); err != nil {
			return err
		}

		pay := func(owner string, amount sdkmath.Int) error {
			if amount.IsZero() {
				return nil
			}

			address, err := sdk.AccAddressFromBech32(owner)
			if err != nil {
				return err
			}

			next, err := cursor.Paid.SafeAdd(amount)
			if err != nil {
				return err
			}

			if next.GT(cursor.Issuance) {
				return fmt.Errorf("issuance ceiling exceeded")
			}

			coins := sdk.NewCoins(
				sdk.NewCoin(monetary.BaseDenom, amount),
			)

			if err := bank.MintCoins(
				cached, RewardModule, coins,
			); err != nil {
				return err
			}

			if err := bank.SendCoinsFromModuleToAccount(
				cached, RewardModule, address, coins,
			); err != nil {
				return err
			}

			cursor.Paid = next
			return nil
		}

		for _, item := range batch {
			cursor.After = item.key
			bond := item.bond

			commission, eligible := cursor.Pools[bond.PoolID]
			if !eligible {
				continue
			}

			stake, err := bond.EarnedStake(cursor.Epoch)
			if err != nil {
				return err
			}

			if stake.IsZero() {
				continue
			}

			total, err := cursor.ProcessedStake.SafeAdd(stake)
			if err != nil {
				return err
			}

			if total.GT(cursor.Stake) {
				return fmt.Errorf("reward stake exceeded")
			}

			reward, err := AllocateBondReward(
				cursor.Issuance,
				cursor.Stake,
				stake,
				commission,
				bond.Owner == bond.PoolID,
			)
			if err != nil {
				return err
			}

			if err := pay(bond.Owner, reward.Delegator); err != nil {
				return err
			}

			if err := pay(bond.PoolID, reward.Commission); err != nil {
				return err
			}

			cursor.ProcessedStake = total
		}

		if !more {
			if !cursor.ProcessedStake.Equal(cursor.Stake) {
				return fmt.Errorf("settlement stake mismatch")
			}

			cursor.Started = false
		}
	} else {
		cursor.Started = false
	}

	minted := cursor.Paid.Sub(before)

	expected, err := supply.SafeAdd(minted)
	if err != nil {
		return err
	}

	actual := bank.GetSupply(
		cached, monetary.BaseDenom,
	).Amount

	if !actual.Equal(expected) {
		return fmt.Errorf("monetary supply mismatch")
	}

	if !cursor.Started {
		if cursor.Epoch == math.MaxInt64 {
			return fmt.Errorf("settlement epoch overflow")
		}

		cached.EventManager().EmitEvent(
			sdk.NewEvent(
				"qoak_settlement",
				sdk.NewAttribute("epoch", fmt.Sprint(cursor.Epoch)),
				sdk.NewAttribute("issued_atoms", cursor.Paid.String()),
			),
		)

		cursor = SettlementCursor{
			Epoch:          cursor.Epoch + 1,
			Stake:          sdkmath.ZeroInt(),
			Issuance:       sdkmath.ZeroInt(),
			Paid:           sdkmath.ZeroInt(),
			ProcessedStake: sdkmath.ZeroInt(),
		}
	}

	raw, err := json.Marshal(cursor)
	if err != nil {
		return err
	}

	if err := store.Set(settlementKey, raw); err != nil {
		return err
	}

	commit()
	return nil
}
