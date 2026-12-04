package app

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

func boundedDecoder(
	decoder sdk.TxDecoder,
) sdk.TxDecoder {
	return func(raw []byte) (sdk.Tx, error) {
		if err := txpolicy.ValidateSize(
			len(raw),
		); err != nil {
			return nil, err
		}

		return decoder(raw)
	}
}
