package ia

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeCategory(t *testing.T) {
	for raw, want := range map[string]string{
		"Personnalité": "Personnalité",
		"personalité":  "Personnalité",
		" LIEU ":       "Lieu",
		"Evenement":    "Événement",
		"événement":    "Événement",
		"institution":  "Institution",
		"oeuvre":       "Œuvre",
		"ŒUVRE":        "Œuvre",
		"equipe":       "Équipe",
		"Autre":        "",
		"":             "",
	} {
		if got := normalizeCategory(raw); got != want {
			t.Errorf("normalizeCategory(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestBackgroundPrompt(t *testing.T) {
	if got := backgroundPrompt(nil); got != "" {
		t.Errorf("no background must add nothing, got %q", got)
	}
	got := backgroundPrompt([]Background{{
		Date:    time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC),
		Title:   "Budget",
		Summary: "Le texte est adopté.",
	}})
	if !strings.Contains(got, "- [11/12/2026] Budget : Le texte est adopté.") {
		t.Errorf("unexpected prompt: %s", got)
	}
}
