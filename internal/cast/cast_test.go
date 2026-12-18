package cast

import (
	"reflect"
	"strings"
	"testing"
)

func TestProfiles(t *testing.T) {
	if len(byName) != 100 || len(secrets) != 100 {
		t.Fatal("expected 100 unique profiles")
	}
	counts := map[string]int{}
	for _, n := range Residents("test") {
		p := byName[n.Name]
		counts[p.Group]++
		if n.Validate() != nil || p.Age < 18 || p.Trait == "" || p.Goal == "" || p.Peer == n.Name || byName[p.Peer].Name == "" || secrets[n.Name] == "" {
			t.Fatal(p)
		}
		n.Disposition = 25
		n.TimesMet = 2
		if strings.Contains(Context(n), secrets[n.Name]) {
			t.Fatal("early secret", p)
		}
		n.TimesMet++
		n.Disposition--
		if Secret(n) != "" {
			t.Fatal("low trust", p)
		}
		n.Disposition++
		if !strings.Contains(Context(n), secrets[n.Name]) {
			t.Fatal("missing secret", p)
		}
	}
	if !reflect.DeepEqual(counts, map[string]int{"Rekan": 12, "Bangsawan": 15, "Niaga": 15, "Militer": 15, "Rohani": 10, "Kriminal": 10, "Warga": 13, "Gaib": 10}) {
		t.Fatal(counts)
	}
}

func TestDistinctHistories(t *testing.T) {
	seen := map[string]bool{}
	for _, n := range Residents("demo") {
		for i, line := range voices[n.Name] {
			if len(line) < 40 || seen[line] || i == 0 && !strings.Contains(Context(n), line) {
				t.Fatal(n.Name)
			}
			seen[line] = true
		}
	}
	if len(seen) != 200 {
		t.Fatal(len(seen))
	}
}
