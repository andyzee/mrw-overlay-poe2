package pad

import (
	"slices"
	"testing"
	"time"
)

var start = time.Unix(1000, 0)

func at(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }

// The buttons' bits are XInput's.
func TestButtonsAreXInputs(t *testing.T) {
	for button, bit := range map[Buttons]Buttons{Up: 0x1, Right: 0x8, Start: 0x10, L3: 0x40, R3: 0x80, LB: 0x100, RB: 0x200, A: 0x1000, B: 0x2000, X: 0x4000, Y: 0x8000} {
		if button != bit {
			t.Errorf("button %#x, want %#x", button, bit)
		}
	}
}

func TestParse(t *testing.T) {
	for combination, want := range map[string]Buttons{"l3+r3": L3 | R3, "back+r3": Back | R3, "off": 0, "": 0, "a": 0, "l3+nothing": 0} {
		if got := Parse(combination); got != want {
			t.Errorf("Parse(%q) = %#x, want %#x", combination, got, want)
		}
	}
}

func TestStickIsADirection(t *testing.T) {
	for _, c := range []struct {
		x, y int16
		want Buttons
	}{{0, 0, 0}, {9000, -9000, 0}, {30000, 12000, Right}, {-32768, 0, Left}, {5000, 25000, Up}, {0, -32768, Down}} {
		if got := stickDirection(c.x, c.y); got != c.want {
			t.Errorf("stick %d, %d is %#x, want %#x", c.x, c.y, got, c.want)
		}
	}
}

func TestKeys(t *testing.T) {
	var k Keys
	k.Hold(B | Down)
	if got := k.See(at(0), B|Down); len(got) != 0 {
		t.Fatalf("held from before: %v", got)
	}
	if got := k.See(at(2000), B|Down); len(got) != 0 {
		t.Fatalf("held from before, a while later: %v", got)
	}
	if got := k.See(at(2010), 0); len(got) != 0 {
		t.Fatalf("let go: %v", got)
	}
	if got := k.See(at(2020), A); !slices.Equal(got, []Press{{"a", 0}}) {
		t.Fatalf("A: %v", got)
	}
	if got := k.See(at(3000), A); len(got) != 0 {
		t.Fatalf("A does not repeat: %v", got)
	}
	k.See(at(3010), 0)
	var downs []Press
	for ms := 4000; ms <= 4500; ms += 10 {
		downs = append(downs, k.See(at(ms), Down)...)
	}
	// Once as it goes down, then at 4350, 4420 (reads are 10 ms apart) and 4490.
	if want := []Press{{"down", 0}, {"down", 1}, {"down", 2}, {"down", 3}}; !slices.Equal(downs, want) {
		t.Fatalf("down held: %v, want %v", downs, want)
	}
	if got := k.See(at(4510), Up); !slices.Equal(got, []Press{{"up", 0}}) {
		t.Fatalf("turned round: %v", got)
	}
}

func TestChord(t *testing.T) {
	const both = L3 | R3
	type read struct {
		ms   int
		down Buttons
		want Gesture
	}
	for name, reads := range map[string][]read{
		"tap":              {{0, L3, None}, {20, both, None}, {150, both, None}, {160, R3, Tap}, {170, 0, None}},
		"hold":             {{0, both, None}, {440, both, None}, {450, both, Hold}, {900, both, None}, {910, 0, None}},
		"tap again":        {{0, both, None}, {50, L3, Tap}, {60, both, None}, {600, both, None}, {610, 0, None}, {700, both, None}, {750, 0, Tap}},
		"one alone":        {{0, L3, None}, {500, L3, None}, {600, 0, None}},
		"with another":     {{0, both, None}, {20, both | A, None}, {40, both, None}, {600, both, None}, {700, 0, None}},
		"while moving":     {{0, both | Up, None}, {80, Up, Tap}},
		"no combination":   {{0, both, None}, {600, both, None}},
		"both at one read": {{0, 0, None}, {10, both, None}, {20, 0, Tap}},
	} {
		combination := Buttons(both)
		if name == "no combination" {
			combination = 0
		}
		var c Chord
		for _, r := range reads {
			if got := c.See(at(r.ms), r.down, combination); got != r.want {
				t.Errorf("%s: at %d ms %v, want %v", name, r.ms, got, r.want)
			}
		}
	}
}
