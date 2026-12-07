package main

import (
	"encoding/json"
	"net/http"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/nodeclient"
)

func balanceHandler(endpoint string) http.HandlerFunc {
	network.ConfigureSDK()

	return func(w http.ResponseWriter, r *http.Request) {
		address := r.URL.Query().Get("address")

		if _, err := sdk.AccAddressFromBech32(address); err != nil {
			http.Error(w, "Invalid QOAK address", 400)
			return
		}

		request := &banktypes.QueryBalanceRequest{
			Address: address,
			Denom:   monetary.BaseDenom,
		}

		response := &banktypes.QueryBalanceResponse{}

		err := nodeclient.Query(
			endpoint,
			"/cosmos.bank.v1beta1.Query/Balance",
			request, response,
		)

		if err != nil {
			http.Error(w, "Node unavailable", 503)
			return
		}

		atoms := "0"

		if response.Balance != nil {
			atoms = response.Balance.Amount.String()
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"address": address,
			"atoms":   atoms,
			"denom":   "QOAK",
			"status":  "connected",
		})
	}
}
