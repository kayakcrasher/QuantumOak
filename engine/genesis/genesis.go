package genesis

import (
	"errors"
	"fmt"
	"sort"

	sdkmath "cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

type Allocation struct {
	PublicKey []byte `json:"public_key"`
	Atoms     int64  `json:"atoms"`
}

type State struct {
	Auth authtypes.GenesisState `json:"auth"`
	Bank banktypes.GenesisState `json:"bank"`
}

func Build(allocations []Allocation) (*State, error) {
	network.ConfigureSDK()

	if len(allocations) == 0 {
		return nil, errors.New("empty genesis allocations")
	}

	type entry struct {
		address string
		key     *mldsa65.PubKey
		amount  int64
	}

	entries := make([]entry, 0, len(allocations))
	seen := make(map[string]bool)

	total := sdkmath.ZeroInt()

	addrCodec := address.Bech32Codec{
		Bech32Prefix: network.AccountPrefix,
	}

	for _, allocation := range allocations {
		key := &mldsa65.PubKey{
			Key: append([]byte(nil), allocation.PublicKey...),
		}

		if err := accounts.ValidatePublicKey(key); err != nil {
			return nil, err
		}

		if allocation.Atoms <= 0 {
			return nil, errors.New("invalid genesis balance")
		}

		total = total.AddRaw(allocation.Atoms)

		if total.GT(monetary.GenesisSupply()) {
			return nil, errors.New("genesis supply exceeds cap")
		}

		addr, err := addrCodec.BytesToString(
			key.Address(),
		)

		if err != nil {
			return nil, err
		}

		if seen[addr] {
			return nil, fmt.Errorf(
				"duplicate genesis account: %s", addr,
			)
		}

		seen[addr] = true

		entries = append(entries, entry{
			address: addr,
			key:     key,
			amount:  allocation.Atoms,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].address < entries[j].address
	})

	authAccounts := make(
		authtypes.GenesisAccounts, 0, len(entries),
	)

	balances := make(
		[]banktypes.Balance, 0, len(entries),
	)

	for i, e := range entries {
		account := authtypes.NewBaseAccount(
			sdk.AccAddress(e.key.Address()),
			e.key,
			uint64(i),
			0,
		)

		authAccounts = append(authAccounts, account)

		coin, err := monetary.Coin(
			sdkmath.NewInt(e.amount),
		)

		if err != nil {
			return nil, err
		}

		balances = append(balances, banktypes.Balance{
			Address: e.address,
			Coins:   sdk.NewCoins(coin),
		})
	}

	auth := authtypes.NewGenesisState(
		authtypes.DefaultParams(),
		authAccounts,
	)

	bank := banktypes.DefaultGenesisState()

	bank.Balances = balances

	bank.Supply = sdk.NewCoins(
		sdk.NewCoin(monetary.BaseDenom, total),
	)

	return &State{
		Auth: *auth,
		Bank: *bank,
	}, nil
}
