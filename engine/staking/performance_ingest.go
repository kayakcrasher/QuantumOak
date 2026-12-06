package staking

import (
	"encoding/json"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var performanceCursorKey = []byte("performance/cursor")

type PerformanceCursor struct {
	Height int64
	Epoch  int64
}

func (k Keeper) IngestCommittedVotes(
	ctx sdk.Context,
	votes []abci.VoteInfo,
) error {
	cached, commit := ctx.CacheContext()
	store := k.store.OpenKVStore(cached)

	height := ctx.BlockHeight()

	epoch, err := k.CurrentEpoch(
		cached, ctx.BlockTime().Unix(),
	)
	if err != nil {
		return err
	}

	raw, err := store.Get(performanceCursorKey)
	if err != nil {
		return err
	}

	enabled, err := k.StakeConsensusEnabled(cached)
	if err != nil {
		return err
	}

	if enabled && raw == nil {
		if height != 1 || len(votes) != 0 {
			return fmt.Errorf("missing initial performance cursor")
		}
	}

	if raw != nil {
		var previous PerformanceCursor

		if err := json.Unmarshal(raw, &previous); err != nil {
			return err
		}

		if previous.Height != height-1 ||
			previous.Epoch < 0 ||
			previous.Epoch > epoch {
			return fmt.Errorf("invalid performance cursor")
		}

		if len(votes) > MaxActiveValidators {
			return fmt.Errorf("too many committed votes")
		}

		snapshot, found, err :=
			k.PreviousPerformanceMembership(cached)
		if err != nil {
			return err
		}

		if enabled && !found {
			return fmt.Errorf("missing historical voting membership")
		}

		if enabled || found {
			if err := ValidatePerformanceMembership(
				snapshot.Members, votes,
			); err != nil {
				return err
			}
		}

		if enabled {
			if err := k.recordEpochBlock(
				cached, previous.Epoch,
			); err != nil {
				return err
			}
		}

		seen := make(map[string]bool, len(votes))

		for _, vote := range votes {
			address := vote.Validator.Address
			identity := string(address)

			if seen[identity] ||
				vote.Validator.Power <= 0 {
				return fmt.Errorf("invalid committed vote")
			}

			seen[identity] = true

			signed := false

			switch vote.BlockIdFlag {
			case cmtproto.BlockIDFlagCommit:
				signed = true
			case cmtproto.BlockIDFlagAbsent,
				cmtproto.BlockIDFlagNil:
			default:
				return fmt.Errorf("invalid block ID flag")
			}

			if err := k.RecordValidatorParticipation(
				cached,
				previous.Epoch,
				previous.Height,
				address,
				signed,
			); err != nil {
				return err
			}
		}
	}

	if enabled && raw != nil && epoch > 0 {
		if err := k.finalizePerformanceThrough(
			cached, epoch-1,
		); err != nil {
			return err
		}
	}

	cursor := PerformanceCursor{
		Height: height,
		Epoch:  epoch,
	}

	raw, err = json.Marshal(cursor)
	if err != nil {
		return err
	}

	if err := store.Set(
		performanceCursorKey, raw,
	); err != nil {
		return err
	}

	commit()
	return nil
}
