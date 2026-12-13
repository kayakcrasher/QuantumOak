package app

import (
	"fmt"
	"github.com/kayakcrasher/QuantumOak/engine/treasury"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (a *Application) EndBlock(
	ctx sdk.Context,
) (sdk.EndBlock, error) {
	if err := a.StakingKeeper.IngestCommittedVotes(
		ctx, ctx.VoteInfos(),
	); err != nil {
		return sdk.EndBlock{}, fmt.Errorf(
			"ingest committed votes: %w", err,
		)
	}

	progress, err := a.StakingKeeper.AdvanceEpoch(ctx)
	if err != nil {
		return sdk.EndBlock{}, fmt.Errorf(
			"advance staking epoch: %w", err,
		)
	}

	ctx.EventManager().EmitEvent(
		sdk.NewEvent(
			"qoak_epoch",
			sdk.NewAttribute(
				"epoch", fmt.Sprint(progress.Epoch),
			),
			sdk.NewAttribute(
				"processed", fmt.Sprint(progress.Processed),
			),
			sdk.NewAttribute(
				"complete", fmt.Sprint(progress.Complete),
			),
		),
	)

	result := sdk.EndBlock{
		Events: ctx.EventManager().ABCIEvents(),
	}

	enabled, err := a.StakingKeeper.StakeConsensusEnabled(ctx)
	if err != nil {
		return sdk.EndBlock{}, err
	}

	if enabled {
		if err := a.StakingKeeper.AdvanceAccountability(ctx); err != nil {
			return sdk.EndBlock{}, fmt.Errorf(
				"advance accountability: %w", err,
			)
		}

		if err := a.StakingKeeper.AdvanceSettlement(
			ctx, a.BankKeeper,
		); err != nil {
			return sdk.EndBlock{}, fmt.Errorf(
				"advance monetary settlement: %w", err,
			)
		}

		updates, err := a.StakingKeeper.AdvanceConsensus(ctx)
		if err != nil {
			return sdk.EndBlock{}, fmt.Errorf(
				"advance consensus: %w", err,
			)
		}

		result.ValidatorUpdates = updates
		if err := a.StakingKeeper.SavePerformanceMembership(
			ctx,
		); err != nil {
			return sdk.EndBlock{}, err
		}

	}

	if err := treasury.RouteFees(
		ctx, a.BankKeeper,
	); err != nil {
		return sdk.EndBlock{}, fmt.Errorf(
			"route protocol fees: %w", err,
		)
	}

	result.Events = ctx.EventManager().ABCIEvents()
	return result, nil
}
