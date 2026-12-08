package main

import "github.com/kayakcrasher/QuantumOak/engine/nodeinit"

func joinNetwork(root, source, checksum, peers string) error {
	return nodeinit.Join(root, source, checksum, peers)
}
