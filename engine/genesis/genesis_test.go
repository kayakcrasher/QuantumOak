package genesis

import (
	"bytes"
	"github.com/cosmos/gogoproto/proto"
	"testing"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/pqcrypto"
)

func allocation(t *testing.T, amount int64) Allocation {
	t.Helper()

	pub, _, err := pqcrypto.Generate()

	if err != nil {
		t.Fatal(err)
	}

	return Allocation{
		PublicKey: pub,
		Atoms:     amount,
	}
}

func TestGenesisSupply(t *testing.T) {
	state, err := Build([]Allocation{
		allocation(t, 100),
		allocation(t, 200),
	})

	if err != nil {
		t.Fatal(err)
	}

	if len(state.Bank.Balances) != 2 {
		t.Fatal("incorrect balance count")
	}

	if len(state.Auth.Accounts) != 2 {
		t.Fatal("incorrect account count")
	}

	supply := state.Bank.Supply.AmountOf(
		monetary.BaseDenom,
	)

	if supply.String() != "300" {
		t.Fatal("incorrect genesis supply")
	}
}

func TestGenesisSupplyBoundary(t *testing.T) {
	_, err := Build([]Allocation{
		allocation(t, monetary.GenesisSupplyAtoms),
	})

	if err != nil {
		t.Fatal(err)
	}
}

func TestRejectExcessiveSupply(t *testing.T) {
	_, err := Build([]Allocation{
		allocation(t, monetary.GenesisSupplyAtoms),
		allocation(t, 1),
	})

	if err == nil {
		t.Fatal("accepted excessive genesis supply")
	}
}

func TestRejectDuplicateAccounts(t *testing.T) {
	a := allocation(t, 100)

	_, err := Build([]Allocation{a, a})

	if err == nil {
		t.Fatal("accepted duplicate genesis account")
	}
}

func TestRejectInvalidAmounts(t *testing.T) {
	for _, amount := range []int64{0, -1} {
		_, err := Build([]Allocation{
			allocation(t, amount),
		})

		if err == nil {
			t.Fatal("accepted invalid balance")
		}
	}
}

func TestRejectMalformedKey(t *testing.T) {
	_, err := Build([]Allocation{
		{
			PublicKey: make([]byte, 32),
			Atoms:     100,
		},
	})

	if err == nil {
		t.Fatal("accepted malformed public key")
	}
}

func TestRejectEmptyGenesis(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("accepted empty genesis")
	}
}

func TestDeterministicGenesis(t *testing.T) {
	a := allocation(t, 100)
	b := allocation(t, 200)

	first, err := Build([]Allocation{a, b})
	if err != nil {
		t.Fatal(err)
	}

	second, err := Build([]Allocation{b, a})
	if err != nil {
		t.Fatal(err)
	}

	x, err := proto.Marshal(&first.Auth)
	if err != nil {
		t.Fatal(err)
	}

	y, err := proto.Marshal(&second.Auth)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(x, y) {
		t.Fatal("auth genesis is not deterministic")
	}

	x, err = proto.Marshal(&first.Bank)
	if err != nil {
		t.Fatal(err)
	}

	y, err = proto.Marshal(&second.Bank)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(x, y) {
		t.Fatal("bank genesis is not deterministic")
	}
}
