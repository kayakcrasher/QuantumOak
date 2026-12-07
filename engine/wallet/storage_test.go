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
	backup := filepath.Join(root, "backup.qoak")
	restored := filepath.Join(root, "restored.qoak")

	password := []byte("test-only-wallet-password")

	original, err := CreateWallet(path, password)
	if err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := CreateWallet(path, password); err == nil {
		t.Fatal("existing wallet overwritten")
	}

	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("original wallet changed")
	}

	_, unlocked, err := UnlockWallet(path, password)
	if err != nil || unlocked != original {
		t.Fatal("persistent wallet recovery failed")
	}

	if err := BackupWallet(
		path, backup, password,
	); err != nil {
		t.Fatal(err)
	}

	recovered, err := RestoreWallet(
		backup, restored, password,
	)
	if err != nil || recovered != original {
		t.Fatal("backup restoration failed")
	}

	if _, err := RestoreWallet(
		backup, path, password,
	); err == nil {
		t.Fatal("restore overwrote existing wallet")
	}

	if _, _, err := UnlockWallet(
		restored, []byte("incorrect-password"),
	); err == nil {
		t.Fatal("incorrect password accepted")
	}
}
