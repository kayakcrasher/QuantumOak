package enrollment

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const MaxBundleBytes = 16 * 1024 * 1024

type Bundle struct {
	Manifest Manifest `json:"manifest"`
	Genesis  []byte   `json:"genesis"`
}

func (b Bundle) Validate() error {
	if err := b.Manifest.Validate(); err != nil {
		return err
	}

	if len(b.Genesis) == 0 ||
		len(b.Genesis) > MaxBundleBytes {
		return fmt.Errorf("invalid genesis size")
	}

	digest := sha256.Sum256(b.Genesis)

	if !strings.EqualFold(
		hex.EncodeToString(digest[:]),
		b.Manifest.GenesisSHA256,
	) {
		return fmt.Errorf("bundle genesis mismatch")
	}

	return nil
}

func LoadBundle(path string) (Bundle, error) {
	var b Bundle

	f, err := os.Open(path)
	if err != nil {
		return b, err
	}
	defer f.Close()

	raw, err := io.ReadAll(
		io.LimitReader(f, MaxBundleBytes+1),
	)
	if err != nil {
		return b, err
	}

	if len(raw) > MaxBundleBytes {
		return b, fmt.Errorf("bundle too large")
	}

	if err := json.Unmarshal(raw, &b); err != nil {
		return b, err
	}

	return b, b.Validate()
}
