package overlay

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// wording.json lists stats the game words differently by value, from its stat
// description files: a Ritual Dagger's implicit reads "Ambushing Hits with this
// Weapon inflict Corrupted Blood on Hit equal to 33% of Damage dealt", while
// the trade site names the same stat after its other wording, "Ambushing Hits
// with this Weapon are Corrupting" (the game's text for a value of 100).
//
// "negatives" are the stats whose negative side has words of its own: "Require
// 2 fewer enemies to be Surrounded" is -2 of the site's "Require # additional
// enemies to be Surrounded". Each lists the negative wording, then the positive
// ones. Those that only swap "reduced" for "increased" or "less" for "more" are
// not listed: turnedWordings makes them.
//
//go:embed data/wording.json
var wordingJSON []byte

type wordings struct {
	other  map[string][]string // the same value in other words
	turned map[string][]string // the value with its sign turned
}

var wordingIndex = sync.OnceValue(func() wordings {
	var doc struct {
		Groups    [][]string `json:"groups"`
		Negatives [][]string `json:"negatives"`
	}
	index := wordings{other: map[string][]string{}, turned: map[string][]string{}}
	if json.Unmarshal(wordingJSON, &doc) != nil {
		return index
	}
	for _, sides := range doc.Negatives {
		negative := normalizeStat(sides[0])
		for _, text := range sides[1:] {
			positive := normalizeStat(text)
			index.turned[negative] = append(index.turned[negative], positive)
			index.turned[positive] = append(index.turned[positive], negative)
		}
	}
	for _, group := range doc.Groups {
		norm := make([]string, len(group))
		for i, text := range group {
			norm[i] = normalizeStat(text)
		}
		for i, key := range norm {
			for j, other := range norm {
				if i != j && other != key {
					index.other[key] = append(index.other[key], other)
				}
			}
		}
	}
	return index
})

// otherWordings are the stat's other wordings for a normalized line.
func otherWordings(normalized string) []string {
	return wordingIndex().other[normalized]
}

// turnedWordings are the wordings a normalized line's stat may have with the
// sign of its value turned. The site lists most stats only one way round: "29%
// reduced Tribute" is searched as "-29% increased Tribute".
func turnedWordings(normalized string) []string {
	var out []string
	for _, swap := range [][2]string{{"reduced", "increased"}, {"increased", "reduced"}, {"less", "more"}, {"more", "less"}} {
		if strings.Contains(normalized, swap[0]) {
			out = append(out, strings.Replace(normalized, swap[0], swap[1], 1))
		}
	}
	return append(out, wordingIndex().turned[normalized]...)
}
