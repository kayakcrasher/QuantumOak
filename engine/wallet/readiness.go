package wallet

import types "github.com/kayakcrasher/QuantumOak/engine/staking/types"

func (w StakeWallet) ValidatorReady(
	ready bool,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	return w.sign(&types.MsgValidatorReady{
		Operator: w.owner(),
		PoolId:   w.owner(),
		Ready:    ready,
	})
}
