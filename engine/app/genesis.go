package app

import (
	"encoding/json"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
)

type GenesisDocument struct {
	StakeConsensus bool                 `json:"stake_consensus"`
	Allocations    []genesis.Allocation `json:"allocations"`
}

func (a *Application) InitMonetaryGenesis(
	ctx sdk.Context,
	req *abci.RequestInitChain,
) (*abci.ResponseInitChain, error) {

	var document GenesisDocument

	if err := json.Unmarshal(
		req.AppStateBytes,
		&document,
	); err != nil {
		return nil, fmt.Errorf(
			"decode genesis: %w", err,
		)
	}

	state, err := genesis.Build(
		document.Allocations,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"invalid monetary genesis: %w", err,
		)
	}

	if err := a.AccountKeeper.AccountNumber.Set(
		ctx,
		uint64(len(state.Auth.Accounts)),
	); err != nil {
		return nil, fmt.Errorf("initialize account sequence: %w", err)
	}

	a.AccountKeeper.InitGenesis(
		ctx,
		state.Auth,
	)

	a.BankKeeper.InitGenesis(
		ctx,
		&state.Bank,
	)

	if err := a.PrincipalKeeper.InitGenesis(
		ctx,
		state.Bank.Balances,
	); err != nil {
		return nil, fmt.Errorf(
			"initialize principal ledger: %w", err,
		)
	}

	if err := a.StakingKeeper.InitClock(
		ctx,
		req.Time.Unix(),
	); err != nil {
		return nil, fmt.Errorf("initialize epoch clock: %w", err)
	}

	if err := a.StakingKeeper.InitBootstrapValidators(
		ctx, req.Validators,
	); err != nil {
		return nil, fmt.Errorf("initialize validators: %w", err)
	}

	if document.StakeConsensus {
		if len(req.Validators) == 0 {
			return nil, fmt.Errorf("missing bootstrap validators")
		}

		if err := a.StakingKeeper.EnableStakeConsensus(ctx); err != nil {
			return nil, err
		}
	}

	return &abci.ResponseInitChain{
		Validators: req.Validators,
	}, nil
}
