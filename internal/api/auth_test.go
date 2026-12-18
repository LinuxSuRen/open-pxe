package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/config"
	"github.com/linuxsuren/open-pxe/internal/logbuf"
	"github.com/linuxsuren/open-pxe/internal/store"
)

func TestAdminBootstrapAndPasswordChange(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	password, created, err := auth.Bootstrap(st, dir)
	if err != nil || !created {
		t.Fatalf("bootstrap failed: created=%v err=%v", created, err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := New(config.Config{DataDir: dir}, st, nil, nil, logger, logbuf.New(10), 8080, "test")
	ts := httptest.NewServer(server.Router())
	defer ts.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// Unauthenticated access is rejected.
	resp, err := client.Get(ts.URL + "/api/v1/settings")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Wrong password does not create a session.
	resp, err = client.Post(ts.URL+"/api/v1/auth/login", "application/json",
		strings.NewReader(`{"username":"admin","password":"wrong"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Login succeeds and must change the password before using the API.
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": password})
	resp, err = client.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("login failed: %d %s", resp.StatusCode, body)
	}
	resp.Body.Close()
	resp, err = client.Get(ts.URL + "/api/v1/settings")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 before password change, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	changeBody, _ := json.Marshal(map[string]string{"old_password": password, "new_password": "new-strong-password-123"})
	resp, err = client.Post(ts.URL+"/api/v1/auth/change-password", "application/json", bytes.NewReader(changeBody))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("change password failed: %d %s", resp.StatusCode, body)
	}
	resp.Body.Close()
	if _, err := os.Stat(auth.PasswordFilePath(dir)); err == nil {
		t.Fatal("initial password file should be removed after password change")
	}

	resp, err = client.Get(ts.URL + "/api/v1/settings")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after password change, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
