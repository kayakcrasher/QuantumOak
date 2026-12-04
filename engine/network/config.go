package network

import (
	"sync"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var configureOnce sync.Once

func ConfigureSDK() {
	configureOnce.Do(func() {
		cfg := sdk.GetConfig()

		cfg.SetBech32PrefixForAccount(
			"qoak", "qoakpub",
		)

		cfg.SetBech32PrefixForValidator(
			"qoakvaloper", "qoakvaloperpub",
		)

		cfg.SetBech32PrefixForConsensusNode(
			"qoakvalcons", "qoakvalconspub",
		)

		cfg.Seal()
	})
}

const (
	AccountPrefix   = "qoak"
	ValidatorPrefix = "qoakvaloper"
	ChainID         = "quantumoak-monetary-devnet-1"
)
