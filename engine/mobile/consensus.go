package mobile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	sdklog "cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	sdkserver "github.com/cosmos/cosmos-sdk/server"

	"github.com/cometbft/cometbft/config"
	cmtlog "github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/node"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"
	"github.com/cometbft/cometbft/proxy"
	"github.com/cometbft/cometbft/types"

	"github.com/kayakcrasher/QuantumOak/engine/app"
	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

var consensusLock sync.Mutex
var consensusNode *node.Node
var consensusDB dbm.DB
var restartRequired bool

func StartNode(home string) error {
	consensusLock.Lock()
	defer consensusLock.Unlock()

	engineLock.Lock()
	defer engineLock.Unlock()

	if restartRequired {
		return fmt.Errorf("restart application before starting again")
	}

	if consensusNode != nil || engineService != nil {
		return fmt.Errorf("node engine already active")
	}

	if !filepath.IsAbs(home) {
		return fmt.Errorf("absolute node directory required")
	}

	bundle, err := enrollment.LoadBundle(
		filepath.Join(filepath.Dir(home), "grove.qoak"),
	)
	if err != nil {
		return err
	}

	cfg := config.DefaultConfig()
	cfg.SetRoot(home)

	cfg.DBBackend = "goleveldb"
	cfg.RPC.ListenAddress = ""
	cfg.RPC.GRPCListenAddress = ""
	cfg.RPC.PprofListenAddress = ""
	cfg.RPC.Unsafe = false

	cfg.P2P.ListenAddress = "tcp://0.0.0.0:26656"
	cfg.P2P.MaxNumInboundPeers = 8
	cfg.P2P.MaxNumOutboundPeers = 8

	cfg.StateSync.Enable = false
	cfg.Instrumentation.Prometheus = false

	configurePeers(cfg, bundle.Manifest.Peers)

	genesis, err := os.ReadFile(cfg.GenesisFile())
	if err != nil {
		return err
	}

	bundle.Genesis = genesis

	if err := bundle.Validate(); err != nil {
		return err
	}

	doc, err := types.GenesisDocFromJSON(genesis)
	if err != nil {
		return err
	}

	if doc.ChainID != network.ChainID {
		return fmt.Errorf("incorrect chain ID")
	}

	key, err := p2p.LoadNodeKey(cfg.NodeKeyFile())
	if err != nil {
		return err
	}

	for _, path := range []string{
		cfg.PrivValidatorKeyFile(),
		cfg.PrivValidatorStateFile(),
	} {
		if _, err := os.Stat(path); err != nil {
			return err
		}
	}

	validator := privval.LoadFilePV(
		cfg.PrivValidatorKeyFile(),
		cfg.PrivValidatorStateFile(),
	)

	data := filepath.Join(home, "application")

	if err := os.MkdirAll(data, 0700); err != nil {
		return err
	}

	db, err := dbm.NewDB(
		"state", dbm.GoLevelDBBackend, data,
	)
	if err != nil {
		return err
	}

	application, err := app.New(
		sdklog.NewNopLogger(), db,
	)
	if err != nil {
		db.Close()
		return err
	}

	creator := proxy.NewLocalClientCreator(
		sdkserver.NewCometABCIWrapper(application),
	)

	n, err := node.NewNode(
		cfg,
		validator,
		key,
		creator,
		node.DefaultGenesisDocProviderFunc(cfg),
		config.DefaultDBProvider,
		node.DefaultMetricsProvider(cfg.Instrumentation),
		cmtlog.NewNopLogger(),
	)

	if err != nil {
		restartRequired = true
		consensusDB = db
		return err
	}

	if err := n.Start(); err != nil {
		restartRequired = true
		consensusDB = db
		return err
	}

	consensusNode = n
	consensusDB = db

	return nil
}

func StopNode() error {
	consensusLock.Lock()
	defer consensusLock.Unlock()

	if consensusNode == nil {
		return nil
	}

	if err := consensusNode.Stop(); err != nil {
		restartRequired = true
		return err
	}

	consensusNode.Wait()
	consensusNode = nil

	restartRequired = true

	return nil
}

func NodeStatus() string {
	consensusLock.Lock()
	defer consensusLock.Unlock()

	status := map[string]any{
		"chain_id":         network.ChainID,
		"running":          false,
		"restart_required": restartRequired,
	}

	if consensusNode != nil {
		status["running"] = consensusNode.IsRunning()
		status["height"] = consensusNode.BlockStore().Height()
		status["peers"] = consensusNode.Switch().Peers().Size()
	}

	data, _ := json.Marshal(status)
	return string(data)
}
