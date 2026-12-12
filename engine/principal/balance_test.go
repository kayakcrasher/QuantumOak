package principal

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func balance(total, principal int64) Balance {
	return Balance{
		Total:     sdkmath.NewInt(total),
		Principal: sdkmath.NewInt(principal),
	}
}

func assertBalance(
	t *testing.T,
	b Balance,
	total, principal int64,
) {
	t.Helper()

	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}

	if !b.Total.Equal(sdkmath.NewInt(total)) ||
		!b.Principal.Equal(sdkmath.NewInt(principal)) {
		t.Fatalf("unexpected balance: %+v", b)
	}
}

func TestGenesisPrincipal(t *testing.T) {
	b := balance(100, 100)
	assertBalance(t, b, 100, 100)
}

func TestRewardsNeverCreatePrincipal(t *testing.T) {
	b := balance(100, 100)

	for i := 0; i < 100; i++ {
		next, err := b.CreditReward(sdkmath.NewInt(10))
		if err != nil {
			t.Fatal(err)
		}
		b = next
	}

	assertBalance(t, b, 1100, 100)
}

func TestPrincipalTransfer(t *testing.T) {
	sender := balance(150, 100)
	recipient := balance(20, 10)

	remaining, moved, err := sender.Debit(
		sdkmath.NewInt(120),
	)
	if err != nil {
		t.Fatal(err)
	}

	recipient, err = recipient.Credit(moved)
	if err != nil {
		t.Fatal(err)
	}

	assertBalance(t, remaining, 30, 0)
	assertBalance(t, moved, 120, 100)
	assertBalance(t, recipient, 140, 110)
}

func TestRewardOnlyTransfer(t *testing.T) {
	sender := balance(100, 0)

	remaining, moved, err := sender.Debit(
		sdkmath.NewInt(50),
	)
	if err != nil {
		t.Fatal(err)
	}

	assertBalance(t, remaining, 50, 0)
	assertBalance(t, moved, 50, 0)
}

func TestPrincipalRoundTrip(t *testing.T) {
	owner := balance(150, 100)
	escrow := balance(0, 0)

	remaining, moved, err := owner.Debit(
		sdkmath.NewInt(120),
	)
	if err != nil {
		t.Fatal(err)
	}

	escrow, err = escrow.Credit(moved)
	if err != nil {
		t.Fatal(err)
	}

	escrow, released, err := escrow.Debit(
		sdkmath.NewInt(120),
	)
	if err != nil {
		t.Fatal(err)
	}

	owner, err = remaining.Credit(released)
	if err != nil {
		t.Fatal(err)
	}

	assertBalance(t, owner, 150, 100)
	assertBalance(t, escrow, 0, 0)
}

func TestRejectInvalidBalances(t *testing.T) {
	for _, b := range []Balance{
		{},
		balance(-1, 0),
		balance(100, -1),
		balance(100, 101),
	} {
		if b.Validate() == nil {
			t.Fatal("invalid balance accepted")
		}
	}
}

func TestRejectOverspending(t *testing.T) {
	b := balance(100, 80)

	for _, amount := range []sdkmath.Int{
		sdkmath.NewInt(101),
		sdkmath.NewInt(-1),
	} {
		if _, _, err := b.Debit(amount); err == nil {
			t.Fatal("invalid debit accepted")
		}
	}
}

func TestRejectNegativeReward(t *testing.T) {
	b := balance(100, 100)

	if _, err := b.CreditReward(
		sdkmath.NewInt(-1),
	); err == nil {
		t.Fatal("negative reward accepted")
	}
}
