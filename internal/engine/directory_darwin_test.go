package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMacFilterDestination(t *testing.T) {
	data, output := t.TempDir(), t.TempDir()
	e := New(Options{Dir: data})
	if _, err := e.FilterPath(); err == nil {
		t.Fatal("missing directory accepted")
	}
	if err := os.WriteFile(filepath.Join(data, "filter-directory"), []byte(output), 0600); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(output, e.Config().FilterName+".filter")
	if got, err := e.FilterPath(); got != want || err != nil {
		t.Fatalf("destination %q, %v; want %q", got, err, want)
	}
	override := filepath.Join(data, "custom.filter")
	if got, err := New(Options{Dir: data, OutPath: override}).FilterPath(); got != override || err != nil {
		t.Fatalf("override %q, %v", got, err)
	}
	if err := os.Remove(output); err != nil {
		t.Fatal(err)
	}
	if _, err := e.FilterPath(); err == nil {
		t.Fatal("removed directory accepted")
	}
}
