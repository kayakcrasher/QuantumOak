package nodeclient

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/cosmos/gogoproto/proto"
)

func Query(endpoint, path string, request, response proto.Message) error {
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

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("node HTTP status: %d", res.StatusCode)
	}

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

	if len(r.Value) == 0 {
		return fmt.Errorf("empty node response")
	}

	return proto.Unmarshal(r.Value, response)
}
