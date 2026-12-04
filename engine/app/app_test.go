package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

func TestApplicationBoot(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	application, err := New(
		log.NewNopLogger(),
		db,
	)

	if err != nil {
		t.Fatal(err)
	}

	if application.BaseApp == nil {
		t.Fatal("missing BaseApp")
	}

	if application.Codec == nil {
		t.Fatal("missing application codec")
	}

	if application.TxConfig == nil {
		t.Fatal("missing transaction configuration")
	}

	if application.Registry == nil {
		t.Fatal("missing interface registry")
	}
}

func TestMountedStores(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	application, err := New(
		log.NewNopLogger(),
		db,
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		authtypes.StoreKey,
		banktypes.StoreKey,
	} {
		if application.Keys[key] == nil {
			t.Fatalf("missing store: %s", key)
		}
	}
}

func TestAccountAddressPrefix(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	application, err := New(
		log.NewNopLogger(),
		db,
	)

	if err != nil {
		t.Fatal(err)
	}

	raw := make([]byte, 20)
	raw[0] = 1

	encoded, err := application.AccountKeeper.
		AddressCodec().BytesToString(raw)

	if err != nil {
		t.Fatal(err)
	}

	if len(encoded) < 5 || encoded[:5] != "qoak1" {
		t.Fatalf("unexpected address: %s", encoded)
	}
}
