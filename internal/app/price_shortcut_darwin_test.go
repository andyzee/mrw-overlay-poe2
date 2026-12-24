package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"poe2filter/internal/i18n"
	"poe2filter/internal/overlay"
	"poe2filter/internal/trade"
)

func TestMacPriceSnapshot(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "data")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stats", "items", "filters", "static"} {
		if err := os.WriteFile(filepath.Join(cache, "trade_"+name+".json"), []byte(`{"result":[]}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := &AppService{overlayCatalog: overlay.NewCatalogStore(dir), overlayClient: trade.NewInteractiveClient("Standard", 1)}
	if got := s.macPriceSnapshot(t.Context(), " "); got.Error != i18n.T("overlay.noCopy") || got.Item != nil {
		t.Fatalf("empty copy: %+v", got)
	}
	if got := s.macPriceSnapshot(t.Context(), "ordinary clipboard text"); got.Error != i18n.T("overlay.notAnItem") || got.Item != nil {
		t.Fatalf("non-item copy: %+v", got)
	}
	got := s.macPriceSnapshot(t.Context(), "Item Class: Rings\nRarity: Rare\nStorm Band\nRuby Ring\n--------\nItem Level: 80\n--------\n+45 to maximum Life")
	if got.Error != "" || got.Item == nil || got.Item.BaseType != "Ruby Ring" || got.Item.ItemLevel != 80 {
		t.Fatalf("copied rare item: %+v", got)
	}
}

func TestAwaitMacItemCopy(t *testing.T) {
	t.Run("unchanged clipboard is never read", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 65*time.Millisecond)
		defer cancel()
		got := awaitMacItemCopy(ctx, func() bool { return false }, func() (string, bool) {
			t.Fatal("read previous item")
			return "", false
		})
		if got != "" {
			t.Fatalf("got stale item %q", got)
		}
	})
	t.Run("new owner supplies item after change", func(t *testing.T) {
		polls, reads := 0, 0
		got := awaitMacItemCopy(t.Context(), func() bool {
			polls++
			return polls >= 2
		}, func() (string, bool) {
			reads++
			if reads == 1 {
				return "", false
			}
			return "new item", true
		})
		if got != "new item" || reads != 2 {
			t.Fatalf("got %q after %d reads", got, reads)
		}
	})
	t.Run("focus lost during read", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		got := awaitMacItemCopy(ctx, func() bool { return true }, func() (string, bool) {
			cancel()
			return "late item", true
		})
		if got != "" {
			t.Fatalf("got item after cancellation: %q", got)
		}
	})
}
