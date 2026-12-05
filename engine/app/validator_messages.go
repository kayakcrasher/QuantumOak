package app

import (
	"context"
	"fmt"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
	types "github.com/kayakcrasher/QuantumOak/engine/staking/types"
)

func (s *stakingMessages) RegisterValidator(
	goctx context.Context,
	msg *types.MsgRegisterValidator,
) (*types.MsgRegisterValidatorResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	operator, err := sdk.AccAddressFromBech32(msg.Operator)
	if err != nil {
		return nil, err
	}

	pool, found, err := s.app.StakingKeeper.GetPool(
		ctx, msg.PoolId,
	)
	if err != nil {
		return nil, err
	}

	if !found || pool.Operator != operator.String() {
		return nil, fmt.Errorf("pool operator required")
	}

	key := &mldsa65.PubKey{
		Key: msg.ConsensusPublicKey,
	}

	ctx.GasMeter().ConsumeGas(
		txpolicy.ValidatorProofGas,
		"validator possession verification",
	)

	if err := staking.VerifyPossession(
		ctx.ChainID(),
		pool.ID,
		key,
		msg.ProofOfPossession,
	); err != nil {
		return nil, err
	}

	if err := s.app.StakingKeeper.RegisterValidator(
		ctx, pool.ID, key,
	); err != nil {
		return nil, err
	}

	return &types.MsgRegisterValidatorResponse{}, nil
}
