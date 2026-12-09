package tests

import (
	"path/filepath"
	"testing"

	"github.com/NuuttiSir/tuiwatchers/internal/storage"
)

// TestTokenSaveAndLoad is the first small test: saving a token and loading it
// back should return the same values.
func TestTokenSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")

	if err := storage.SaveToken(path, "access-token", "user-id"); err != nil {
		t.Fatalf("SaveToken: %v", err)
	}

	got, err := storage.TokenLoad(path)
	if err != nil {
		t.Fatalf("TokenLoad: %v", err)
	}

	if got.AccessToken != "access-token" || got.UserID != "user-id" {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}
