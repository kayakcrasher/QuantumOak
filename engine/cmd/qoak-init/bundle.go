package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
)

func joinBundle(root, source string) error {
	b, err := enrollment.LoadBundle(source)
	if err != nil {
		return err
	}

	temporary, err := os.MkdirTemp("", "qoak-enrollment-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)

	genesis := filepath.Join(temporary, "genesis.json")

	if err := os.WriteFile(
		genesis, b.Genesis, 0600,
	); err != nil {
		return err
	}

	if err := os.MkdirAll(
		filepath.Dir(root), 0700,
	); err != nil {
		return err
	}

	return joinNetwork(
		root,
		genesis,
		b.Manifest.GenesisSHA256,
		strings.Join(b.Manifest.Peers, ","),
	)
}
