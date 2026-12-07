// Disposable CI transaction fixture.
// Never use this deterministic key on a real network.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	sdklog "cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/kayakcrasher/QuantumOak/engine/app"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

func main() {
	public := flag.Bool("public", false, "Print fixture public key")
	flag.Parse()

	key, err := mldsa65.GenPrivKeyFromSeed(
		make([]byte, 32),
	)
	if err != nil {
		panic(err)
	}

	if *public {
		fmt.Printf("%x", key.PubKey().Bytes())
		return
	}

	recipient, _, err := wallet.GenerateIdentity()
	if err != nil {
		panic(err)
	}

	db := dbm.NewMemDB()
	defer db.Close()

	application, err := app.New(
		sdklog.NewNopLogger(), db,
	)
	if err != nil {
		panic(err)
	}

	tx, err := wallet.Transfer(
		application.TxConfig,
		&key,
		sdk.AccAddress(recipient.PubKey().Address()),
		sdk.NewCoins(sdk.NewInt64Coin(
			monetary.BaseDenom, 100000000,
		)),
		sdk.NewCoins(sdk.NewInt64Coin(
			monetary.BaseDenom, 10000,
		)),
		1000000,
		network.ChainID,
		0,
		0,
	)
	if err != nil {
		panic(err)
	}

	senderID, err := wallet.DescribeIdentity(key.PubKey())
	if err != nil {
		panic(err)
	}

	recipientID, err := wallet.DescribeIdentity(recipient.PubKey())
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(
		"/tmp/qoak-logs/accounts.txt",
		[]byte(senderID.Address+"\n"+recipientID.Address+"\n"),
		0600,
	); err != nil {
		panic(err)
	}

	fmt.Print(hex.EncodeToString(tx))

}
