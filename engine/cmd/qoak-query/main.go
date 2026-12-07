package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"time"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func query(endpoint, path string, request, response proto.Message) error {
	raw, err := proto.Marshal(request)
	if err != nil {
		return err
	}

	params := url.Values{}
	params.Set("path", fmt.Sprintf("%q", path))
	params.Set("data", "0x"+hex.EncodeToString(raw))

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	res, err := client.Get(
		endpoint + "/abci_query?" + params.Encode(),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var result struct {
		Error  json.RawMessage `json:"error"`
		Result struct {
			Response struct {
				Code  uint32 `json:"code"`
				Log   string `json:"log"`
				Value []byte `json:"value"`
			} `json:"response"`
		} `json:"result"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return err
	}

	if len(result.Error) > 0 && string(result.Error) != "null" {
		return fmt.Errorf("RPC: %s", result.Error)
	}

	r := result.Result.Response

	if r.Code != 0 {
		return fmt.Errorf("ABCI %d: %s", r.Code, r.Log)
	}

	return proto.Unmarshal(r.Value, response)
}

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

		if err := query(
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

	if err := query(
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
