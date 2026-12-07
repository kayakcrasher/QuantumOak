package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
)

func main() {
	genesis := flag.String(
		"genesis", "", "Shared genesis file",
	)
	manifest := flag.String(
		"manifest", "", "Network manifest",
	)

	flag.Parse()

	m, err := enrollment.Load(*manifest)
	if err != nil {
		panic(err)
	}

	raw, err := os.ReadFile(*genesis)
	if err != nil {
		panic(err)
	}

	b := enrollment.Bundle{
		Manifest: m,
		Genesis:  raw,
	}

	if err := b.Validate(); err != nil {
		panic(err)
	}

	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		panic(err)
	}

	if len(data) > enrollment.MaxBundleBytes {
		panic("bundle exceeds maximum size")
	}

	fmt.Println(string(data))
}
