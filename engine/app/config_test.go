package app

import (
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

func TestNativeModuleAddresses(t *testing.T) {
	ConfigureSDK()
	ConfigureSDK()

	cfg := sdk.GetConfig()

	if cfg.GetBech32AccountAddrPrefix() != "qoak" {
		t.Fatal("incorrect account prefix")
	}

	if cfg.GetBech32ValidatorAddrPrefix() != "qoakvaloper" {
		t.Fatal("incorrect validator prefix")
	}

	if cfg.GetBech32ConsensusAddrPrefix() != "qoakvalcons" {
		t.Fatal("incorrect consensus prefix")
	}

	for _, name := range []string{
		"quantumoak_protocol",
		authtypes.FeeCollectorName,
	} {
		addr := authtypes.NewModuleAddress(name).String()

		if !strings.HasPrefix(addr, "qoak1") {
			t.Fatalf("incorrect module address: %s", addr)
		}
	}
}
