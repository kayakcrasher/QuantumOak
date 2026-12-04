package app

import (
	"encoding/json"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
)

type GenesisDocument struct {
	Allocations []genesis.Allocation `json:"allocations"`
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

	a.AccountKeeper.InitGenesis(
		ctx,
		state.Auth,
	)

	a.BankKeeper.InitGenesis(
		ctx,
		&state.Bank,
	)

	return &abci.ResponseInitChain{
		Validators: req.Validators,
	}, nil
}
