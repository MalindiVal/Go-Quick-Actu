package trending

import (
	"testing"
	"time"
)

func mentions(keyword string, firstID int, sources ...string) []Mention {
	var out []Mention
	for i, s := range sources {
		out = append(out, Mention{
			Keyword: keyword, ArticleID: firstID + i, Source: s, SourceType: "media",
			PublishedAt: time.Date(2026, 12, 8, 8, i, 0, 0, time.UTC), Topic: "Politique",
		})
	}
	return out
}

func TestComputeRanksNewSubjectsAboveUsualOnes(t *testing.T) {
	var recent []Mention
	recent = append(recent, mentions("Gouvernement", 1, "A", "B", "C", "D")...)
	recent = append(recent, mentions("Motion de censure", 10, "A", "B", "C")...)
	recent = append(recent, mentions("Solo", 20, "A", "A")...) // one source only

	baseline := map[string]int{"gouvernement": 40} // 4 per window: usual
	got := Compute(recent, baseline, Options{MinSources: 2, BaselineWindows: 10})

	if len(got) != 2 {
		t.Fatalf("got %d trends, want 2: %+v", len(got), got)
	}
	if got[0].Keyword != "Motion de censure" || got[0].Status != StatusNew {
		t.Errorf("first = %q (%s), want new subject first", got[0].Keyword, got[0].Status)
	}
	if got[1].Status != StatusSteady {
		t.Errorf("Gouvernement status = %s, want steady", got[1].Status)
	}
}

func TestComputeMergesSpellingsAndSameSubject(t *testing.T) {
	var recent []Mention
	recent = append(recent, mentions("Sébastien Lecornu", 1, "A", "B", "C")...)
	recent = append(recent, mentions("sébastien  lecornu", 4, "D")...)
	recent = append(recent, mentions("Lecornu", 1, "A", "B", "C")...) // same articles
	recent = append(recent, mentions("Économie", 30, "A", "B")...)    // excluded

	got := Compute(recent, nil, Options{Exclude: []string{"économie"}})
	if len(got) != 1 {
		t.Fatalf("got %d trends, want 1: %+v", len(got), got)
	}
	tr := got[0]
	if tr.Keyword != "Sébastien Lecornu" || tr.Articles != 4 || tr.Sources != 4 {
		t.Errorf("trend = %+v", tr)
	}
	if len(tr.Related) != 1 || tr.Related[0] != "Lecornu" {
		t.Errorf("related = %v, want [Lecornu]", tr.Related)
	}
}
