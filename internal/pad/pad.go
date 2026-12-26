// Package pad reads the game controllers connected to the computer: which
// buttons are down, and what the player means by them.
package pad

import (
	"slices"
	"strings"
	"time"
)

// Buttons are the buttons held down, a bit each. The first sixteen are
// XInput's own; the triggers count as buttons, and the left stick as the
// directional pad.
type Buttons uint32

const (
	Up Buttons = 1 << iota
	Down
	Left
	Right
	Start
	Back
	L3
	R3
	LB
	RB
	_ // the guide button, not reported
	_
	A
	B
	X
	Y
	LT
	RT
)

const directions = Up | Down | Left | Right

// names are the buttons by the names the pages know them by.
var names = []struct {
	button Buttons
	name   string
}{
	{Up, "up"}, {Down, "down"}, {Left, "left"}, {Right, "right"}, {Start, "start"}, {Back, "back"},
	{L3, "l3"}, {R3, "r3"}, {LB, "lb"}, {RB, "rb"}, {A, "a"}, {B, "b"}, {X, "x"}, {Y, "y"}, {LT, "lt"}, {RT, "rt"},
}

// Parse is the buttons of a combination such as "l3+r3", 0 for one that is
// not at least two buttons: the game sees every press too, so a single one
// would also do what it does there.
func Parse(combination string) Buttons {
	var all Buttons
	parts := strings.Split(combination, "+")
	for _, part := range parts {
		i := slices.IndexFunc(names, func(n struct {
			button Buttons
			name   string
		}) bool {
			return n.name == part
		})
		if i < 0 {
			return 0
		}
		all |= names[i].button
	}
	if len(parts) < 2 {
		return 0
	}
	return all
}

// stickDirection is the direction a stick is pushed in, 0 near its middle.
func stickDirection(x, y int16) Buttons {
	const enough = 18000 // of 32767: well past the middle's play
	ax, ay := abs(x), abs(y)
	switch {
	case max(ax, ay) < enough:
		return 0
	case ax > ay && x > 0:
		return Right
	case ax > ay:
		return Left
	case y > 0:
		return Up
	}
	return Down
}

func abs(v int16) int {
	if v < 0 {
		return -int(v)
	}
	return int(v)
}

// Press is a button going down, or one held long enough to count again:
// Repeat is how many times it has.
type Press struct {
	Button string `json:"button"`
	Repeat int    `json:"repeat"`
}

// A direction or trigger held repeats after a moment, then quickly.
const (
	repeatAfter = 350 * time.Millisecond
	repeatEvery = 65 * time.Millisecond
	repeating   = directions | LT | RT
)

// Keys turns the buttons held from read to read into presses.
type Keys struct {
	down   Buttons
	next   time.Time // the held ones count again then
	repeat int
}

// Hold takes b as held already: none of it is a press until it is let go.
func (k *Keys) Hold(b Buttons) { *k = Keys{down: b} }

// See is what was pressed since the last read, b being held at now.
func (k *Keys) See(now time.Time, b Buttons) (pressed []Press) {
	fresh := b &^ k.down
	held := b & repeating
	switch {
	case held == 0 || held != k.down&repeating:
		k.next, k.repeat = now.Add(repeatAfter), 0
	case k.next.IsZero():
		// Held since before the presses were listened to.
	case !now.Before(k.next):
		k.next, k.repeat = now.Add(repeatEvery), k.repeat+1
		fresh |= held
	}
	k.down = b
	for _, n := range names {
		if fresh&n.button != 0 {
			repeat := 0
			if n.button&held != 0 {
				repeat = k.repeat
			}
			pressed = append(pressed, Press{n.name, repeat})
		}
	}
	return pressed
}

// Gesture is what the player did with the combination.
type Gesture int

const (
	None Gesture = iota
	Tap          // pressed and let go
	Hold         // held down
)

// holdFor is how long the combination is held to count as Hold.
const holdFor = 450 * time.Millisecond

// Chord follows a combination of buttons from read to read.
type Chord struct {
	since time.Time // all of it has been down
	spent bool      // done with until all of it is up
}

// See is what the player did with the combination, b being held at now. A
// button of another kind held with it makes it something else, meant for the
// game.
func (c *Chord) See(now time.Time, b, combination Buttons) Gesture {
	all := combination != 0 && b&combination == combination
	if all && b&^(combination|directions) != 0 {
		c.since, c.spent = time.Time{}, true
	}
	switch {
	case c.spent:
		c.spent = b&combination != 0
	case all && c.since.IsZero():
		c.since = now
	case all && now.Sub(c.since) >= holdFor:
		c.since, c.spent = time.Time{}, true
		return Hold
	case !all && !c.since.IsZero():
		c.since, c.spent = time.Time{}, b&combination != 0
		return Tap
	}
	return None
}
