package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMacHUDGameLog(t *testing.T) {
	data, support, other := t.TempDir(), t.TempDir(), t.TempDir()
	logPath := func(root string) string {
		p := filepath.Join(root, "Cache", "Logs", "Client.txt")
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	check := func(want string) {
		t.Helper()
		if got := macGameLogPath(data, support); got != want {
			t.Fatalf("log = %q, want %q", got, want)
		}
	}
	check("")
	steam := logPath(filepath.Join(support, "Steam", "steamapps", "common", "Path of Exile 2"))
	check(steam)
	dir := filepath.Join(other, "Preferences", "ItemFilters")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "filter-directory"), []byte(dir), 0600); err != nil {
		t.Fatal(err)
	}
	check(steam)
	check(logPath(other))
	custom := filepath.Join(other, "offline", "Client.txt")
	if err := os.WriteFile(filepath.Join(data, "game-log-path"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	check(custom)
}
