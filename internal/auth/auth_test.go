package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxsuren/open-pxe/internal/store"
)

func TestGeneratePassword(t *testing.T) {
	pw, err := GeneratePassword(20)
	if err != nil {
		t.Fatal(err)
	}
	if len(pw) != 20 {
		t.Fatalf("expected 20 characters, got %d", len(pw))
	}
	if strings.ContainsAny(pw, "0O1lI") {
		t.Fatalf("password contains ambiguous characters: %q", pw)
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("a-strong-password")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "a-strong-password") {
		t.Fatal("valid password was rejected")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("invalid password was accepted")
	}
}

func TestHashLinuxPassword(t *testing.T) {
	hash, err := HashLinuxPassword("ubuntu-test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$6$") {
		t.Fatalf("expected SHA-512 crypt hash, got %q", hash)
	}
}

func TestBootstrapOnlyOnce(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	password, created, err := Bootstrap(st, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !created || len(password) < 16 {
		t.Fatalf("expected a generated password, created=%v len=%d", created, len(password))
	}
	info, err := os.Stat(PasswordFilePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 password file, got %o", info.Mode().Perm())
	}
	if _, created, err := Bootstrap(st, dir); err != nil || created {
		t.Fatalf("second bootstrap should be silent, created=%v err=%v", created, err)
	}
}
