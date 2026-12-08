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
to := flag.String("to", "", "recipient address")
amount := flag.Int64("amount", 1000000, "amount in atoms")
fromSeed := flag.String("from-seed", "", "32-byte hex seed (optional)")
flag.Parse()

if *to == "" {
fmt.Fprintln(os.Stderr, "usage: qoak-send -to ADDRESS [-amount ATOMS] [-from-seed HEX]")
os.Exit(1)
}

var key mldsa65.PrivKey
var err error
if *fromSeed != "" {
seed, err := hex.DecodeString(*fromSeed)
if err != nil || len(seed) != 32 {
fmt.Fprintln(os.Stderr, "from-seed must be 32-byte hex")
os.Exit(1)
}
key, err = mldsa65.GenPrivKeyFromSeed(seed)
if err != nil {
panic(err)
}
} else {
key, err = mldsa65.GenPrivKey()
if err != nil {
panic(err)
}
fmt.Fprintf(os.Stderr, "generated sender pubkey: %x\n", key.PubKey().Bytes())
}

recipient, err := sdk.AccAddressFromBech32(*to)
if err != nil {
fmt.Fprintln(os.Stderr, "invalid recipient:", err)
os.Exit(1)
}

db := dbm.NewMemDB()
defer db.Close()
application, err := app.New(sdklog.NewNopLogger(), db)
if err != nil {
panic(err)
}

tx, err := wallet.Transfer(
application.TxConfig,
&key,
recipient,
sdk.NewCoins(sdk.NewInt64Coin(monetary.BaseDenom, *amount)),
sdk.NewCoins(sdk.NewInt64Coin(monetary.BaseDenom, 10000)),
1000000,
network.ChainID,
0,
0,
)
if err != nil {
panic(err)
}

fmt.Println(hex.EncodeToString(tx))
}
