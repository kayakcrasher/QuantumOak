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

	"github.com/cometbft/cometbft/abci/server"
	"github.com/cometbft/cometbft/libs/service"

	"github.com/kayakcrasher/QuantumOak/engine/app"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

var engineLock sync.Mutex
var engineDB dbm.DB
var engineService service.Service

const abciAddress = "tcp://127.0.0.1:26658"

func StartEngine(home string) error {
	consensusLock.Lock()
	defer consensusLock.Unlock()

	if consensusNode != nil || restartRequired {
		return fmt.Errorf("unified node owns the engine")
	}

	engineLock.Lock()
	defer engineLock.Unlock()

	if engineService != nil {
		return fmt.Errorf("engine already running")
	}

	if !filepath.IsAbs(home) {
		return fmt.Errorf("absolute node directory required")
	}

	if _, err := NodeID(home); err != nil {
		return fmt.Errorf("node not enrolled: %w", err)
	}

	if _, err := os.Stat(
		filepath.Join(home, "config", "genesis.json"),
	); err != nil {
		return fmt.Errorf("missing genesis: %w", err)
	}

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

	abci, err := server.NewServer(
		abciAddress,
		"socket",
		sdkserver.NewCometABCIWrapper(application),
	)
	if err != nil {
		db.Close()
		return err
	}

	if err := abci.Start(); err != nil {
		db.Close()
		return err
	}

	engineDB = db
	engineService = abci

	return nil
}

func StopEngine() error {
	engineLock.Lock()
	defer engineLock.Unlock()

	if engineService == nil {
		return nil
	}

	if err := engineService.Stop(); err != nil {
		return err
	}

	<-engineService.Quit()

	err := engineDB.Close()

	engineService = nil
	engineDB = nil

	return err
}

func EngineStatus() string {
	engineLock.Lock()
	defer engineLock.Unlock()

	running := engineService != nil &&
		engineService.IsRunning()

	data, _ := json.Marshal(map[string]any{
		"chain_id":          network.ChainID,
		"monetary_engine":   running,
		"consensus_managed": false,
		"abci":              abciAddress,
	})

	return string(data)
}
