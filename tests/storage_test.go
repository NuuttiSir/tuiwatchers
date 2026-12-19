package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/NuuttiSir/tuiwatchers/internal/storage"
)

func TestSaveTokenWritesJSONWith0600(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")

	if err := storage.SaveToken(path, "access-token", "user-id"); err != nil {
		t.Fatalf("SaveToken() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissions = %o, want %o", perm, 0o600)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !json.Valid(data) {
		t.Fatalf("file content is not valid JSON: %q", data)
	}

	var got storage.TokenFile
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.AccessToken != "access-token" {
		t.Errorf("AccessToken = %q, want %q", got.AccessToken, "access-token")
	}
	if got.UserID != "user-id" {
		t.Errorf("UserID = %q, want %q", got.UserID, "user-id")
	}
	if got.RefreshToken != "" {
		t.Errorf("RefreshToken = %q, want empty", got.RefreshToken)
	}
}

func TestTokenLoadRoundTripsSaveToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")

	if err := storage.SaveToken(path, "access-token", "user-id"); err != nil {
		t.Fatalf("SaveToken() error = %v", err)
	}
	got, err := storage.TokenLoad(path)
	if err != nil {
		t.Fatalf("TokenLoad() error = %v", err)
	}
	if got.AccessToken != "access-token" {
		t.Errorf("AccessToken = %q, want %q", got.AccessToken, "access-token")
	}
	if got.UserID != "user-id" {
		t.Errorf("UserID = %q, want %q", got.UserID, "user-id")
	}
	if got.RefreshToken != "" {
		t.Errorf("RefreshToken = %q, want empty", got.RefreshToken)
	}
}

func TestTokenLoadErrors(t *testing.T) {
	dir := t.TempDir()
	malformed := filepath.Join(dir, "malformed.json")
	if err := os.WriteFile(malformed, []byte("{not valid json"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "missing file", path: filepath.Join(dir, "missing.json")},
		{name: "malformed JSON", path: malformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := storage.TokenLoad(tt.path); err == nil {
				t.Fatal("TokenLoad() error = nil, want error")
			}
		})
	}
}

func TestCheckTokenFileCreatesWhenMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")

	if err := storage.CheckTokenFile(path); err != nil {
		t.Fatalf("CheckTokenFile() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("token file was not created: %v", err)
	}
	if _, err := storage.TokenLoad(path); err != nil {
		t.Errorf("created token file is not loadable: %v", err)
	}
}

func TestCheckTokenFileLeavesExistingIntact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")
	existing := []byte(`{"access_token":"keep-me","user_id":"42"}`)
	if err := os.WriteFile(path, existing, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := storage.CheckTokenFile(path); err != nil {
		t.Fatalf("CheckTokenFile() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != string(existing) {
		t.Errorf("file content = %q, want %q", got, existing)
	}
}

func TestTokenFilePathHonorsXDGConfigHome(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CONFIG_HOME is only honored by os.UserConfigDir on Linux")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := storage.TokenFilePath()
	if err != nil {
		t.Fatalf("TokenFilePath() error = %v", err)
	}
	want := filepath.Join(dir, "tuiwatchers", "tokens.json")
	if got != want {
		t.Errorf("TokenFilePath() = %q, want %q", got, want)
	}
	info, err := os.Stat(filepath.Dir(got))
	if err != nil {
		t.Fatalf("config directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Errorf("%q is not a directory", filepath.Dir(got))
	}
}
