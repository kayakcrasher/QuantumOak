package wallet

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
)

const WalletFilename = "wallet.qoak"

func DefaultWalletPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(
		root, "QuantumOak", WalletFilename,
	), nil
}

func persistVault(path string, data []byte) error {
	if len(data) == 0 || len(data) > MaxVaultBytes {
		return fmt.Errorf("invalid vault size")
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, ".qoak-vault-*")
	if err != nil {
		return err
	}

	defer os.Remove(f.Name())
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return err
	}

	if err := f.Sync(); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	// Publish without replacing an existing wallet.
	return os.Link(f.Name(), path)
}

func readVault(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() > MaxVaultBytes {
		return nil, fmt.Errorf("invalid wallet file")
	}

	data, err := io.ReadAll(
		io.LimitReader(f, MaxVaultBytes+1),
	)
	if err != nil {
		return nil, err
	}

	if len(data) > MaxVaultBytes {
		return nil, fmt.Errorf("wallet file too large")
	}

	return data, nil
}

func CreateWallet(
	path string, password []byte,
) (PublicIdentity, error) {
	key, identity, err := GenerateIdentity()
	if err != nil {
		return PublicIdentity{}, err
	}

	data, err := SealIdentity(key, password)
	if err != nil {
		return PublicIdentity{}, err
	}

	if err := persistVault(path, data); err != nil {
		return PublicIdentity{}, err
	}

	return identity, nil
}

func UnlockWallet(
	path string, password []byte,
) (cryptotypes.PrivKey, PublicIdentity, error) {
	data, err := readVault(path)
	if err != nil {
		return nil, PublicIdentity{}, err
	}

	return OpenIdentity(data, password)
}

func BackupWallet(
	source, destination string,
	password []byte,
) error {
	data, err := readVault(source)
	if err != nil {
		return err
	}

	if _, _, err := OpenIdentity(
		data, password,
	); err != nil {
		return err
	}

	return persistVault(destination, data)
}

func RestoreWallet(
	backup, destination string,
	password []byte,
) (PublicIdentity, error) {
	data, err := readVault(backup)
	if err != nil {
		return PublicIdentity{}, err
	}

	_, identity, err := OpenIdentity(data, password)
	if err != nil {
		return PublicIdentity{}, err
	}

	if err := persistVault(destination, data); err != nil {
		return PublicIdentity{}, err
	}

	return identity, nil
}
