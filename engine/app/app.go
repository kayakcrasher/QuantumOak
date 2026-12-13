package app

import (
	consensuskeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensustypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	stakingtypes "github.com/kayakcrasher/QuantumOak/engine/staking/types"

	"fmt"

	"cosmossdk.io/log/v2"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/gogoproto/proto"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"

	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/cosmos/cosmos-sdk/x/tx/signing"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	"github.com/kayakcrasher/QuantumOak/engine/principal"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
	"github.com/kayakcrasher/QuantumOak/engine/treasury"
)

const (
	Name            = "QuantumOak"
	AccountPrefix   = "qoak"
	ValidatorPrefix = "qoakvaloper"
)

type Application struct {
	*baseapp.BaseApp

	Codec    codec.Codec
	TxConfig client.TxConfig

	Registry codectypes.InterfaceRegistry

	AccountKeeper   authkeeper.AccountKeeper
	BankKeeper      bankkeeper.BaseKeeper
	StakingKeeper   staking.Keeper
	PrincipalKeeper principal.Keeper

	Keys map[string]*storetypes.KVStoreKey
}

func New(
	logger log.Logger,
	db dbm.DB,
) (*Application, error) {
	ConfigureSDK()

	registry, err := codectypes.NewInterfaceRegistryWithOptions(
		codectypes.InterfaceRegistryOptions{
			ProtoFiles: proto.HybridResolver,
			SigningOptions: signing.Options{
				AddressCodec: address.Bech32Codec{
					Bech32Prefix: AccountPrefix,
				},
				ValidatorAddressCodec: address.Bech32Codec{
					Bech32Prefix: ValidatorPrefix,
				},
			},
		},
	)

	if err != nil {
		return nil, err
	}

	accounts.RegisterInterfaces(registry)
	authtypes.RegisterInterfaces(registry)
	banktypes.RegisterInterfaces(registry)
	stakingtypes.RegisterInterfaces(registry)

	appCodec := codec.NewProtoCodec(registry)

	txConfig := authtx.NewTxConfig(
		appCodec,
		authtx.DefaultSignModes,
	)

	base := baseapp.NewBaseApp(
		Name,
		logger,
		db,
		boundedDecoder(txConfig.TxDecoder()),
		baseapp.SetChainID(network.ChainID),
	)

	base.SetInterfaceRegistry(registry)
	base.SetTxEncoder(txConfig.TxEncoder())

	keys := storetypes.NewKVStoreKeys(
		authtypes.StoreKey,
		banktypes.StoreKey,
		consensustypes.StoreKey,
		staking.StoreKey,
		principal.StoreKey,
	)

	permissions := map[string][]string{
		staking.RewardModule:       {authtypes.Minter},
		authtypes.FeeCollectorName: nil,
		staking.EscrowModule:       nil,
	}

	for _, module := range treasury.Modules() {
		permissions[module] = nil
	}

	authority := authtypes.NewModuleAddress(
		"quantumoak_protocol",
	).String()

	accountKeeper := authkeeper.NewAccountKeeper(
		appCodec,
		runtime.NewKVStoreService(
			keys[authtypes.StoreKey],
		),
		authtypes.ProtoBaseAccount,
		permissions,
		address.Bech32Codec{
			Bech32Prefix: AccountPrefix,
		},
		AccountPrefix,
		authority,
	)

	blocked := map[string]bool{
		authtypes.NewModuleAddress(staking.RewardModule).String(): true,
		authtypes.NewModuleAddress(staking.EscrowModule).String(): true,
		authtypes.NewModuleAddress(
			authtypes.FeeCollectorName,
		).String(): true,
	}

	for _, module := range treasury.Modules() {
		blocked[authtypes.NewModuleAddress(module).String()] = true
	}

	bankKeeper := bankkeeper.NewBaseKeeper(
		appCodec,
		runtime.NewKVStoreService(
			keys[banktypes.StoreKey],
		),
		accountKeeper,
		blocked,
		authority,
		logger,
	)

	application := &Application{
		BaseApp:         base,
		Codec:           appCodec,
		TxConfig:        txConfig,
		Registry:        registry,
		AccountKeeper:   accountKeeper,
		BankKeeper:      bankKeeper,
		StakingKeeper:   staking.NewKeeper(runtime.NewKVStoreService(keys[staking.StoreKey])),
		PrincipalKeeper: principal.NewKeeper(runtime.NewKVStoreService(keys[principal.StoreKey])),
		Keys:            keys,
	}

	consensusKeeper := consensuskeeper.NewKeeper(
		appCodec,
		runtime.NewKVStoreService(
			keys[consensustypes.StoreKey],
		),
		authority,
		runtime.EventService{},
	)

	base.SetParamStore(
		consensusKeeper.ParamsStore,
	)

	base.SetInitChainer(
		application.InitMonetaryGenesis,
	)

	if err := application.configureTransactions(); err != nil {
		return nil, fmt.Errorf("configure transactions: %w", err)
	}

	application.configureQueries()

	base.SetEndBlocker(application.EndBlock)

	base.MountKVStores(keys)

	if err := base.LoadLatestVersion(); err != nil {
		return nil, fmt.Errorf(
			"load application state: %w", err,
		)
	}

	return application, nil
}
