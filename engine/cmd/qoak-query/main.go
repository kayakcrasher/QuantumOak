package main

import (
	"flag"
	"fmt"
	"github.com/kayakcrasher/QuantumOak/engine/nodeclient"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func main() {
	endpoint := flag.String(
		"rpc", "http://127.0.0.1:26657", "Node RPC",
	)
	address := flag.String("address", "", "QOAK account")
	supply := flag.Bool("supply", false, "Query total supply")

	flag.Parse()

	if *supply {
		request := &banktypes.QuerySupplyOfRequest{
			Denom: monetary.BaseDenom,
		}
		response := &banktypes.QuerySupplyOfResponse{}

		if err := nodeclient.Query(
			*endpoint,
			"/cosmos.bank.v1beta1.Query/SupplyOf",
			request, response,
		); err != nil {
			panic(err)
		}

		fmt.Println(response.Amount.Amount.String())
		return
	}

	if *address == "" {
		panic("account address required")
	}

	request := &banktypes.QueryBalanceRequest{
		Address: *address,
		Denom:   monetary.BaseDenom,
	}

	response := &banktypes.QueryBalanceResponse{}

	if err := nodeclient.Query(
		*endpoint,
		"/cosmos.bank.v1beta1.Query/Balance",
		request, response,
	); err != nil {
		panic(err)
	}

	if response.Balance == nil {
		fmt.Println("0")
		return
	}

	fmt.Println(response.Balance.Amount.String())
}
