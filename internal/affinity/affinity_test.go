package affinity

import (
	"strings"
	"testing"
)

// The game has 19 Lesser affinities of three bonuses, 59 Moderate ones of
// five and 19 Greater ones of seven.
func TestBuiltInTableIsWhole(t *testing.T) {
	table, err := Parse(embeddedJSON)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	byStat := map[string]Affinity{}
	for _, a := range table.Affinities {
		tier, _, _ := strings.Cut(a.Name, " ")
		count[tier]++
		if want := map[string]int{"Lesser": 3, "Moderate": 5, "Greater": 7}[tier]; len(a.Bonuses) != want {
			t.Errorf("%s has %d bonuses, want %d", a.Name, len(a.Bonuses), want)
		}
		for _, line := range a.Bonuses {
			if strings.ContainsAny(line, "[]{}|\n") {
				t.Errorf("%s: markup left in %q", a.Name, line)
			}
		}
		byStat[a.Stat] = a
	}
	if count["Lesser"] != 19 || count["Moderate"] != 59 || count["Greater"] != 19 || len(count) != 3 {
		t.Errorf("tiers %v", count)
	}
	a := byStat["explicit.stat_1867001943|9"]
	if a.Name != "Lesser Resilience Affinity" || a.Tag != "Armour" || a.Bonuses[0] != "12% increased Armour" {
		t.Errorf("stat ...943|9 is %+v", a)
	}
}

func TestParseRefusesABrokenTable(t *testing.T) {
	const head = `{"version":1,"built":"2030-01-01T00:00:00Z","affinities":[`
	const one = `{"stat":"explicit.stat_1|1","name":"A","tag":"Fire","bonuses":["x"]}`
	if _, err := Parse([]byte(head + one + `]}`)); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{
		"another version": strings.Replace(head+one+`]}`, `"version":1`, `"version":2`, 1),
		"no build time":   `{"version":1,"affinities":[` + one + `]}`,
		"empty":           head + `]}`,
		"listed twice":    head + one + `,` + one + `]}`,
		"no tag":          head + `{"stat":"explicit.stat_1|1","name":"A","bonuses":["x"]}]}`,
		"an empty bonus":  head + `{"stat":"explicit.stat_1|1","name":"A","tag":"Fire","bonuses":[" "]}]}`,
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
