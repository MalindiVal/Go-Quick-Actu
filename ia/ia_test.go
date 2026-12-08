package ia

import "testing"

func chainNames(t *testing.T) []string {
	t.Helper()
	var names []string
	for _, p := range providerChain() {
		names = append(names, p.name)
	}
	return names
}

// Une clé API cloud dans l'environnement ne suffit pas : sans
// IA_FALLBACK=true, seul le modèle local est appelé.
func TestProviderChainIsLocalOnlyByDefault(t *testing.T) {
	t.Setenv("IA_PROVIDER", "")
	t.Setenv("IA_FALLBACK", "")
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("OPENAI_API_KEY", "sk-test")

	got := chainNames(t)
	if len(got) != 1 || got[0] != localProvider.name {
		t.Fatalf("providerChain() = %v, want only %q", got, localProvider.name)
	}
}

func TestProviderChainFallbackOptIn(t *testing.T) {
	t.Setenv("IA_PROVIDER", "local")
	t.Setenv("IA_FALLBACK", "true")
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("OPENAI_API_KEY", "")

	got := chainNames(t)
	want := []string{localProvider.name, claudeProvider.name}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("providerChain() = %v, want %v", got, want)
	}
}

func TestNormalizeKeywords(t *testing.T) {
	raw := []string{"  Budget ", "budget", "", "Assemblée  nationale", "déficit"}
	for i := 0; i < 20; i++ {
		raw = append(raw, "thème "+string(rune('a'+i)))
	}

	got := normalizeKeywords(raw)
	if len(got) != KeywordsPerArticle {
		t.Fatalf("got %d keywords, want %d: %q", len(got), KeywordsPerArticle, got)
	}
	want := []string{"Budget", "Assemblée nationale", "déficit", "thème a"}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("keyword %d = %q, want %q", i, got[i], w)
		}
	}
}
