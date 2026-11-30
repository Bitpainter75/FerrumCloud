package files

import (
	"context"
	"fmt"
	"testing"
)

// Im Eingang zählen vorgeschlagene Korrespondenten und Schlagworte für Filter und Leiste, solange
// keine gesetzt sind.
func TestDocsFilterUsesInboxSuggestions(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "rechnung.pdf", "%PDF-1.4")
	tag := e.createTag(e.anna, "Rechnung", false)
	corr := e.createCorr(e.anna, "Stadtwerke")
	e.do(e.anna, "POST", "/docs/item", map[string]any{"area": a.ID, "path": "rechnung.pdf"})
	if _, err := e.m.db.ExecContext(context.Background(), `UPDATE documents SET status = 'inbox', correspondent_id = NULL,
		sug_correspondent_id = ?, sug_tag_ids = ? WHERE area_id = ? AND path = 'rechnung.pdf'`,
		corr.ID, fmt.Sprintf("%d", tag.ID), a.ID); err != nil {
		t.Fatal(err)
	}
	count := func(q string) int {
		var out struct {
			Total int `json:"total"`
		}
		r := e.do(e.anna, "GET", "/docs?"+q, nil)
		if r.code != 200 {
			t.Fatalf("%s: %d %s", q, r.code, r.body)
		}
		r.json(t, &out)
		return out.Total
	}
	if n := count(fmt.Sprintf("correspondent=%d", corr.ID)); n != 1 {
		t.Fatalf("Korrespondent aus Vorschlag: %d", n)
	}
	if n := count(fmt.Sprintf("tag=%d", tag.ID)); n != 1 {
		t.Fatalf("Schlagwort aus Vorschlag: %d", n)
	}
	var f struct {
		Tags           []facetCount `json:"tags"`
		Correspondents []facetCount `json:"correspondents"`
	}
	e.do(e.anna, "GET", "/docs/facets", nil).json(t, &f)
	if len(f.Correspondents) != 1 || f.Correspondents[0].Count != 1 || len(f.Tags) != 1 {
		t.Fatalf("Leiste: %+v", f)
	}
	// Abgelegt zählt nur noch der gesetzte Korrespondent.
	e.m.db.ExecContext(context.Background(), `UPDATE documents SET status = 'filed' WHERE area_id = ?`, a.ID)
	if n := count(fmt.Sprintf("correspondent=%d", corr.ID)); n != 0 {
		t.Fatalf("abgelegt ohne gesetzten Korrespondenten: %d", n)
	}
}
