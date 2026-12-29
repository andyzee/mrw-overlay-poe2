package app

import (
	"runtime"
	"testing"
	"time"

	"poe2filter/internal/engine"
)

// A filter written before the game started was read as it began; one
// written later still waits for a reload.
func TestReloadStillDue(t *testing.T) {
	written := time.Date(2026, 11, 13, 23, 0, 0, 0, time.Local)
	for _, c := range []struct {
		start time.Time
		want  bool
	}{
		{time.Time{}, true},
		{written.Add(-time.Hour), true},
		{written, true},
		{written.Add(time.Minute), false},
	} {
		if got := reloadStillDue(written.UnixNano(), c.start); got != c.want {
			t.Errorf("game started %v: due %v, want %v", c.start, got, c.want)
		}
	}
}

func TestFilterReloadAfterLoadingScreen(t *testing.T) {
	s := &AppService{eng: engine.New(engine.Options{Dir: t.TempDir()})}
	defer s.eng.Stop()
	cfg := s.eng.Config()
	cfg.ReloadInGame = true
	s.filterWritten(cfg)
	due := s.reloadDue.Load()
	if runtime.GOOS == "darwin" {
		if due != 0 || s.eng.Config().ReloadInGame {
			t.Fatal("automatic filter reload enabled on macOS")
		}
		s.reloadDue.Store(1)
		s.tryReload(1, func(string) bool { t.Fatal("sent a command without a key press"); return true })
		return
	}
	if due == 0 {
		t.Fatal("write did not queue a reload")
	}
	s.tryReload(due, func(string) bool { return false })
	if s.reloadDue.Load() != due {
		t.Fatal("blocked reload should retry")
	}
	s.tryReload(due, func(string) bool { s.reloadDue.Store(due + 1); return false })
	if s.reloadDue.Load() != due+1 {
		t.Fatal("lost newer write")
	}
	var count int
	send := func(text string) bool {
		if text != "/reloaditemfilter" {
			t.Errorf("unexpected line: %s", text)
		}
		count++
		return true
	}
	s.tryReload(due, send)
	s.tryReload(due+1, send)
	s.tryReload(due+1, send)
	if count != 1 || s.reloadDue.Load() != 0 {
		t.Fatalf("sent %d, pending %d", count, s.reloadDue.Load())
	}
	s.filterWritten(cfg)
	cfg.ReloadInGame = false
	s.filterWritten(cfg)
	if s.reloadDue.Load() != 0 {
		t.Fatal("disabled reload stayed queued")
	}
}
