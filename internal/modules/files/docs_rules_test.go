package files

import (
	"reflect"
	"testing"
	"time"
)

func TestRuleMatches(t *testing.T) {
	text := "Stadtwerke Musterstadt GmbH\nIhre Stromrechnung für November"
	cases := []struct {
		name string
		rule Rule
		file string
		want bool
	}{
		{"content any word", Rule{Enabled: true, Match: "any", ContentContains: "Gaswerk, stadtwerke"}, "a.pdf", true},
		{"content miss", Rule{Enabled: true, Match: "any", ContentContains: "Telekom"}, "a.pdf", false},
		{"filename", Rule{Enabled: true, Match: "any", FilenameContains: "rechnung"}, "Rechnung_2026.pdf", true},
		{"any: one condition enough", Rule{Enabled: true, Match: "any", ContentContains: "Telekom", FilenameContains: "scan"}, "scan01.pdf", true},
		{"all: both needed", Rule{Enabled: true, Match: "all", ContentContains: "stadtwerke", FilenameContains: "scan"}, "brief.pdf", false},
		{"all: every word", Rule{Enabled: true, Match: "all", ContentContains: "stadtwerke, strom"}, "a.pdf", true},
		{"all: one word missing", Rule{Enabled: true, Match: "all", ContentContains: "stadtwerke, wasser"}, "a.pdf", false},
		{"all matching", Rule{Enabled: true, Match: "all", ContentContains: "november", FilenameContains: "scan"}, "scan.pdf", true},
		{"disabled", Rule{Enabled: false, Match: "any", ContentContains: "stadtwerke"}, "a.pdf", false},
		{"no condition never matches", Rule{Enabled: true, Match: "any"}, "a.pdf", false},
		{"blank words ignored", Rule{Enabled: true, Match: "any", ContentContains: " , ,"}, "a.pdf", false},
	}
	for _, tc := range cases {
		if got := ruleMatches(tc.rule, text, tc.file, ""); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}

func TestFillTemplateAndSafePath(t *testing.T) {
	added := time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)
	v := templateValues{Correspondent: "Stadtwerke", Date: "2025-12-31", Added: added, Title: "Strom", Filename: "scan01"}
	if got := fillTemplate("Rechnungen/{correspondent}/{year}/{month}-{day} {title} ({filename})", v); got != "Rechnungen/Stadtwerke/2025/12-31 Strom (scan01)" {
		t.Fatalf("fill: %q", got)
	}
	v.Date = ""
	if got := fillTemplate("{year}/{month}", v); got != "2026/03" {
		t.Fatalf("fill with added date: %q", got)
	}

	cases := map[string]string{
		"Rechnungen/Stadtwerke/2025":  "Rechnungen/Stadtwerke/2025",
		"/a//b/":                      "a/b",
		"../../etc/passwd":            "etc/passwd",
		"a/./b":                       "a/b",
		".ferrumnix/trash":            "_.ferrumnix/trash",
		"Firma AG\\Briefe":            "Firma AG/Briefe",
		"Tab\there/x":                 "Tabhere/x",
		"   ":                         "",
		"{correspondent}/{year} leer": "{correspondent}/{year} leer",
	}
	for in, want := range cases {
		if got := safeFolderPath(in); got != want {
			t.Errorf("safeFolderPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSuggest(t *testing.T) {
	added := time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)
	names := map[int64]string{5: "Stadtwerke", 6: "Telekom/Deutschland"}
	corr := func(id int64) string { return names[id] }
	rules := []Rule{
		{ID: 1, Enabled: true, Match: "any", ContentContains: "telekom", CorrespondentID: 6, TargetPathTemplate: "Verträge/{correspondent}"},
		{ID: 2, Enabled: true, Match: "any", ContentContains: "stadtwerke", CorrespondentID: 5, TagIDs: []int64{3, 4},
			TargetAreaID: 9, TargetPathTemplate: "Rechnungen/{correspondent}/{year}", TitleTemplate: "{correspondent} {month}/{year}"},
		{ID: 3, Enabled: true, Match: "any", ContentContains: "rechnung", TagIDs: []int64{8}},
	}

	got := suggest(rules, "Stadtwerke: Ihre Rechnung", "scan01.pdf", "", "2025-12-31", added, 2, corr)
	want := Suggestion{Title: "Stadtwerke 12/2025", CorrespondentID: 5, TagIDs: []int64{3, 4}, Date: "2025-12-31",
		TargetAreaID: 9, TargetPath: "Rechnungen/Stadtwerke/2025", RuleIDs: []int64{2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("suggest:\n got %+v\nwant %+v", got, want)
	}

	// Ein Schrägstrich im Namen des Korrespondenten wird zu einer weiteren Ordnerebene, nie zu
	// einem Ausbruch; ohne eigenen Bereich gilt der des Eingangs.
	got = suggest(rules, "Telekom", "brief.pdf", "", "", added, 2, corr)
	if got.TargetPath != "Verträge/Telekom/Deutschland" || got.TargetAreaID != 2 || got.Title != "brief" || got.CorrespondentID != 6 {
		t.Fatalf("telekom: %+v", got)
	}

	got = suggest(rules, "nichts", "x.pdf", "", "", added, 2, corr)
	if got.CorrespondentID != 0 || got.TargetPath != "" || len(got.TagIDs) != 0 || got.Title != "x" || len(got.RuleIDs) != 0 {
		t.Fatalf("no match: %+v", got)
	}
}

func TestIDLists(t *testing.T) {
	if joinIDs([]int64{3, 7, 12}) != "3,7,12" || joinIDs(nil) != "" {
		t.Fatal("joinIDs")
	}
	if !reflect.DeepEqual(splitIDs("3, 7,x,,12,-1"), []int64{3, 7, 12}) || len(splitIDs("")) != 0 {
		t.Fatal("splitIDs")
	}
}
