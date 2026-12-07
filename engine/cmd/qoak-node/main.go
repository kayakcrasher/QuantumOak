package main

import (
	"flag"
	"fmt"
	sdkserver "github.com/cosmos/cosmos-sdk/server"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	sdklog "cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"

	abciserver "github.com/cometbft/cometbft/abci/server"

	"github.com/kayakcrasher/QuantumOak/engine/app"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	root := flag.String(
		"home",
		filepath.Join(home, ".quantumoak", "monetary-devnet-1"),
		"QuantumOak node directory",
	)
	abciAddress := flag.String(
		"abci",
		"tcp://127.0.0.1:26658",
		"Local ABCI listener",
	)
	abciAddress := flag.String(
		"abci",
		"tcp://127.0.0.1:26658",
		"Local ABCI listener",
	)
	flag.Parse()

	data := filepath.Join(*root, "application")

	if err := os.MkdirAll(data, 0700); err != nil {
		return err
	}

	db, err := dbm.NewDB(
		"state", dbm.GoLevelDBBackend, data,
	)
	if err != nil {
		return err
	}
	defer db.Close()

	application, err := app.New(
		sdklog.NewNopLogger(), db,
	)
	if err != nil {
		return err
	}

	server, err := abciserver.NewServer(
		*abciAddress,
		"socket",
		sdkserver.NewCometABCIWrapper(application),
	)
	if err != nil {
		return err
	}

	if err := server.Start(); err != nil {
		return err
	}
	defer server.Stop()

	fmt.Println("QUANTUMOAK NATIVE ENGINE")
	fmt.Println("Chain:", network.ChainID)
	fmt.Println("State:", data)
	fmt.Println("ABCI:", *abciAddress)
	fmt.Println("Awaiting consensus engine")

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	<-signals
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Print(err)
	}
}
