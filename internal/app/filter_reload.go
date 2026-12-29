package app

import (
	"runtime"
	"time"

	"poe2filter/internal/filter"
)

// The game reads its item filter again only when told to. With the setting
// on, a newly written filter is reloaded through the chat line
// /reloaditemfilter, typed in as the game commands are, once the next
// loading screen is over: the player is not typing into the chat then, and
// the chat opens and closes before the area can be played. The line reloads
// whichever filter the game has selected.
const reloadFilterLine = "/reloaditemfilter"

// reloadSettle is how long the line waits after a loading screen, until the
// game takes keys again.
const reloadSettle = time.Second

// filterWritten notes a newly written filter for the game to reload.
func (s *AppService) filterWritten(cfg filter.Config) {
	if runtime.GOOS == "darwin" || !cfg.ReloadInGame {
		s.reloadDue.Store(0)
		return
	}
	s.reloadDue.Store(time.Now().UnixNano())
	// The game may be in front already, with nothing else reading its log.
	if path, _ := s.gameLog.Load().(string); path != "" {
		s.whispers.Follow(path)
	}
}

// loadingScreenOver sends the reload line for a filter written before the
// loading screen that just ended.
func (s *AppService) loadingScreenOver() {
	due := s.reloadDue.Load()
	if due == 0 {
		return
	}
	go func() {
		time.Sleep(reloadSettle)
		s.tryReload(due, s.sendChatCommand)
	}()
}

func (s *AppService) tryReload(due int64, send func(string) bool) {
	// A new write, a settings change or a new session can supersede this
	// reload during the settling delay.
	if due == 0 || !s.reloadDue.CompareAndSwap(due, 0) {
		return
	}
	if !s.eng.Config().ReloadInGame || !reloadStillDue(due, s.whispers.SessionStart()) {
		return
	}
	// The next loading screen can retry a blocked send. Never replace a
	// newer write with the old one.
	if !send(reloadFilterLine) {
		s.reloadDue.CompareAndSwap(0, due)
	}
}

// reloadStillDue tells whether a filter written at due (Unix nanoseconds)
// still has to be reloaded: a game started after it read it as it began.
func reloadStillDue(due int64, gameStart time.Time) bool {
	return gameStart.IsZero() || gameStart.UnixNano() <= due
}
