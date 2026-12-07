package enrollment

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/kayakcrasher/QuantumOak/engine/network"
)

const Version = 1
const Protocol = "QuantumOak/P2P/MLKEM768/v1"

type Manifest struct {
	Version       int      `json:"version"`
	ChainID       string   `json:"chain_id"`
	Protocol      string   `json:"protocol"`
	GenesisSHA256 string   `json:"genesis_sha256"`
	Peers         []string `json:"peers"`
}

func (m Manifest) Validate() error {
	if m.Version != Version {
		return fmt.Errorf("unsupported manifest version")
	}

	if m.ChainID != network.ChainID {
		return fmt.Errorf("incorrect chain ID")
	}

	if m.Protocol != Protocol {
		return fmt.Errorf("incorrect network protocol")
	}

	digest, err := hex.DecodeString(m.GenesisSHA256)

	if err != nil || len(digest) != 32 {
		return fmt.Errorf("invalid genesis checksum")
	}

	if len(m.Peers) == 0 || len(m.Peers) > 64 {
		return fmt.Errorf("invalid bootstrap peer count")
	}

	seen := map[string]bool{}

	for _, peer := range m.Peers {
		id, address, ok := strings.Cut(peer, "@")
		raw, err := hex.DecodeString(id)

		if !ok || err != nil || len(raw) != 32 ||
			id != strings.ToLower(id) {
			return fmt.Errorf("invalid peer identity")
		}

		host, port, err := net.SplitHostPort(address)

		if err != nil || host == "" {
			return fmt.Errorf("invalid peer address")
		}

		n, err := strconv.Atoi(port)

		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid peer port")
		}

		if seen[id] {
			return fmt.Errorf("duplicate peer identity")
		}

		seen[id] = true
	}

	return nil
}

func Load(path string) (Manifest, error) {
	var m Manifest

	f, err := os.Open(path)
	if err != nil {
		return m, err
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil {
		return m, err
	}

	if len(raw) > 65536 {
		return m, fmt.Errorf("manifest too large")
	}

	if err := json.Unmarshal(raw, &m); err != nil {
		return m, err
	}

	return m, m.Validate()
}
