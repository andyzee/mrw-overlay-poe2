// Package affinity knows what the Affinity modifiers of the jewel Pale
// Sovereign's Demand do. The jewel and the trade site only name them ("Grants
// Lesser Resilience Affinity").
//
// The table (data/affinities.json) is made from the game's own files. A newer
// one can come with a game data pack (Use).
package affinity

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed data/affinities.json
var embeddedJSON []byte

// Version is the table layout this package reads.
const Version = 1

// Affinity is one of the modifiers. Stat is its trade stat with the option
// that names it ("explicit.stat_1867001943|9"). Tag is the modifier tag it
// counts equipped items by; Bonuses are its lines as the game words and
// numbers them.
type Affinity struct {
	Stat    string   `json:"stat"`
	Name    string   `json:"name"`
	Tag     string   `json:"tag"`
	Bonuses []string `json:"bonuses"`
}

// Table is a parsed affinities.json. Game is the game version it was made
// from, Built when.
type Table struct {
	Version    int        `json:"version"`
	Game       string     `json:"game"`
	Built      time.Time  `json:"built"`
	Affinities []Affinity `json:"affinities"`
}

// Parse reads a table and checks that every affinity can be found and shown.
func Parse(raw []byte) (*Table, error) {
	t := &Table{}
	if err := json.Unmarshal(raw, t); err != nil {
		return nil, err
	}
	if t.Version != Version {
		return nil, fmt.Errorf("table version %d, this app reads %d", t.Version, Version)
	}
	if t.Built.IsZero() {
		return nil, errors.New("table has no build time")
	}
	if len(t.Affinities) == 0 {
		return nil, errors.New("table has no affinities")
	}
	seen := make(map[string]bool, len(t.Affinities))
	for i, a := range t.Affinities {
		if !strings.Contains(a.Stat, ".stat_") || a.Name == "" || a.Tag == "" || len(a.Bonuses) == 0 {
			return nil, fmt.Errorf("affinity %d (%s) has no stat, name, tag or bonuses", i, a.Name)
		}
		if seen[a.Stat] {
			return nil, fmt.Errorf("%s is listed twice", a.Stat)
		}
		seen[a.Stat] = true
		for _, line := range a.Bonuses {
			if strings.TrimSpace(line) == "" {
				return nil, fmt.Errorf("%s has an empty bonus", a.Name)
			}
		}
	}
	return t, nil
}

var embedded = sync.OnceValue(func() *Table {
	t, err := Parse(embeddedJSON)
	if err != nil {
		// The tests read the built-in file; without it the names stand alone.
		return &Table{}
	}
	return t
})

var downloaded atomic.Pointer[Table]

// Load returns the table in use: a downloaded one, else the built-in.
func Load() *Table {
	if t := downloaded.Load(); t != nil {
		return t
	}
	return embedded()
}

// EmbeddedBuilt is when the table built into the app was made.
func EmbeddedBuilt() time.Time { return embedded().Built }

// Use puts a downloaded table in place of the built-in one; nil goes back to
// the built-in table.
func Use(t *Table) { downloaded.Store(t) }
