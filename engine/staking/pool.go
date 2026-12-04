package staking

import (
	"errors"
	"strings"
	"unicode/utf8"

	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/kayakcrasher/QuantumOak/engine/accounts"
)

type Pool struct {
	ID            string
	Operator      string
	Name          string
	Category      Category
	CommissionBPS int64
}

func NewPool(
	key cryptotypes.PubKey,
	name string,
	category Category,
	commission int64,
) (Pool, error) {
	if err := accounts.ValidatePublicKey(key); err != nil {
		return Pool{}, err
	}

	name = strings.TrimSpace(name)

	if !utf8.ValidString(name) ||
		len(name) == 0 || len(name) > 64 {
		return Pool{}, errors.New("invalid pool name")
	}

	if !category.Valid() {
		return Pool{}, errors.New("invalid pool category")
	}

	if err := ValidateCommission(commission); err != nil {
		return Pool{}, err
	}

	operator := sdk.AccAddress(key.Address()).String()

	return Pool{
		ID:            operator,
		Operator:      operator,
		Name:          name,
		Category:      category,
		CommissionBPS: commission,
	}, nil
}
