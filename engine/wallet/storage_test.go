package wallet

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistentWalletLifecycle(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "wallet.qoak")
	restored := filepath.Join(root, "restored.qoak")

	password := []byte("test-only-wallet-password")
	newPassword := []byte("different-local-password")

	phrase, err := GenerateMnemonic()
	if err != nil {
		t.Fatal(err)
	}

	original, err := CreateMnemonicWallet(
		path, phrase, password,
	)
	if err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := CreateMnemonicWallet(
		path, phrase, password,
	); err == nil {
		t.Fatal("existing wallet overwritten")
	}

	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("original wallet changed")
	}

	if bytes.Contains(after, []byte(phrase)) {
		t.Fatal("plaintext mnemonic persisted")
	}

	_, unlocked, err := UnlockWallet(path, password)
	if err != nil || unlocked != original {
		t.Fatal("wallet unlock failed")
	}

	recovered, err := CreateMnemonicWallet(
		restored, phrase, newPassword,
	)
	if err != nil || recovered != original {
		t.Fatal("mnemonic restoration failed")
	}

	_, unlocked, err = UnlockWallet(
		restored, newPassword,
	)
	if err != nil || unlocked != original {
		t.Fatal("restored identity mismatch")
	}

	if _, _, err := UnlockWallet(
		restored, password,
	); err == nil {
		t.Fatal("old password accepted")
	}

	if _, err := CreateMnemonicWallet(
		filepath.Join(root, "invalid.qoak"),
		"invalid phrase", password,
	); err == nil {
		t.Fatal("invalid mnemonic accepted")
	}
}
