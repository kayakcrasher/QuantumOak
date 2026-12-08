package mobile

import (
	"encoding/json"
	"fmt"

	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
)

func Version() string {
	return "0.1.0-alpha"
}

func ValidateBundle(raw []byte) (string, error) {
	if len(raw) > enrollment.MaxBundleBytes {
		return "", fmt.Errorf("bundle too large")
	}

	var bundle enrollment.Bundle

	if err := json.Unmarshal(raw, &bundle); err != nil {
		return "", err
	}

	if err := bundle.Validate(); err != nil {
		return "", err
	}

	result, err := json.Marshal(bundle.Manifest)

	return string(result), err
}
