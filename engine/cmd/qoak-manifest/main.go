package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/cometbft/cometbft/types"

	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
)

func main() {
	genesis := flag.String("genesis", "", "Shared genesis file")
	peers := flag.String("peers", "", "Bootstrap peers")
	flag.Parse()

	raw, err := os.ReadFile(*genesis)
	if err != nil {
		panic(err)
	}

	doc, err := types.GenesisDocFromJSON(raw)
	if err != nil {
		panic(err)
	}

	digest := sha256.Sum256(raw)

	m := enrollment.Manifest{
		Version:       enrollment.Version,
		ChainID:       doc.ChainID,
		Protocol:      enrollment.Protocol,
		GenesisSHA256: hex.EncodeToString(digest[:]),
		Peers:         strings.Split(*peers, ","),
	}

	if err := m.Validate(); err != nil {
		panic(err)
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))
}
