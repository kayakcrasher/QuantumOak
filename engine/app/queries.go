package app

import (
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

func (a *Application) configureQueries() {
	authtypes.RegisterQueryServer(
		a.GRPCQueryRouter(),
		authkeeper.NewQueryServer(a.AccountKeeper),
	)

	banktypes.RegisterQueryServer(
		a.GRPCQueryRouter(),
		bankkeeper.NewQuerier(&a.BankKeeper),
	)
}
