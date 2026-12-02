// Package ia analyzes article content (keywords, topic classification) and
// synthesizes multi-source coverage of a news story. By default it uses a
// local model served by Ollama, with Claude and OpenAI as optional
// fallbacks (see providerChain).
package ia

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"

	"goquickactu/models"
	"goquickactu/topics"
)

type provider struct {
	name string
	ask  func(ctx context.Context, prompt string, maxTokens int64, effort anthropic.BetaOutputConfigEffort) (string, error)
}

var (
	localProvider = provider{"local (Ollama)", func(ctx context.Context, p string, n int64, _ anthropic.BetaOutputConfigEffort) (string, error) {
		return askOllama(ctx, p, n)
	}}
	claudeProvider = provider{"Claude", askClaude}
	openaiProvider = provider{"OpenAI", func(ctx context.Context, p string, n int64, _ anthropic.BetaOutputConfigEffort) (string, error) {
		return askOpenAI(ctx, p, n)
	}}
)

// providerChain returns the models to try, in order. IA_PROVIDER picks the
// primary one ("local" by default, or "claude"/"openai"); the others follow
// as fallbacks, but only when their API key is configured, so a purely
// local setup never tries to reach a cloud API.
func providerChain() []provider {
	primary := strings.ToLower(strings.TrimSpace(os.Getenv("IA_PROVIDER")))

	var chain []provider
	switch primary {
	case "claude":
		chain = []provider{claudeProvider, localProvider}
	case "openai":
		chain = []provider{openaiProvider, localProvider}
	default:
		chain = []provider{localProvider}
	}

	if primary != "claude" && os.Getenv("ANTHROPIC_API_KEY") != "" {
		chain = append(chain, claudeProvider)
	}
	if primary != "openai" && os.Getenv("OPENAI_API_KEY") != "" {
		chain = append(chain, openaiProvider)
	}
	return chain
}

// askWithFallback tries each provider of providerChain in order, logging
// why one failed before moving to the next, and decodes the first JSON
// answer into out.
//
// Each provider gets its own timeout: sharing one deadline would leave a
// fallback no time at all after a slow primary model timed out.
//
// effort only applies to Claude (Opus 5.5 always thinks; effort sets how
// much). maxTokens covers thinking plus the answer, so leave headroom.
func askWithFallback(timeout time.Duration, prompt string, maxTokens int64, effort anthropic.BetaOutputConfigEffort, out interface{}) error {
	var raw string
	var err error
	for i, p := range providerChain() {
		if i > 0 {
			log.Printf("ia: falling back to %s", p.name)
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		raw, err = p.ask(ctx, prompt, maxTokens, effort)
		cancel()
		if err == nil {
			break
		}
		log.Printf("ia: %s call failed: %v", p.name, err)
	}
	if err != nil {
		return fmt.Errorf("ia: every provider failed, last error: %w", err)
	}

	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return fmt.Errorf("ia: empty model response")
	}

	return json.Unmarshal([]byte(raw), out)
}

type analysisResponse struct {
	Keywords []string `json:"keywords"`
	Topic    string   `json:"topic"`
}

// AnalyzeContent extracts 5 keywords from content and classifies it into
// one of the known news topics (topics.Topics), in a single model call.
// If the model returns a topic outside that fixed list, topic comes back
// empty rather than erroring, since the caller treats "uncategorized" as
// a valid, tolerated outcome.
func AnalyzeContent(content string) (keywords []string, topic string, err error) {

	prompt := `
Tu es un assistant qui analyse un article de presse.
Extrait exactement 5 mots-clés pertinents et classe l'article dans EXACTEMENT
un des sujets suivants : ` + strings.Join(topics.Topics, ", ") + `

Réponds UNIQUEMENT en JSON valide au format :
{
  "keywords": ["mot1", "mot2", "mot3", "mot4", "mot5"],
  "topic": "un des sujets ci-dessus"
}

Article :
` + content

	var parsed analysisResponse
	if err := askWithFallback(2*time.Minute, prompt, 4096, anthropic.BetaOutputConfigEffortLow, &parsed); err != nil {
		return nil, "", err
	}

	for i := range parsed.Keywords {
		parsed.Keywords[i] = strings.TrimSpace(parsed.Keywords[i])
	}

	parsed.Topic = strings.TrimSpace(parsed.Topic)
	if !topics.IsValid(parsed.Topic) {
		log.Printf("model returned unknown topic %q, leaving article uncategorized", parsed.Topic)
		parsed.Topic = ""
	}

	return parsed.Keywords, parsed.Topic, nil
}

// SourceViewpoint describes how one source frames a news story, as part of
// a Synthesis.
type SourceViewpoint struct {
	Source           string `json:"source"`
	PoliticalLeaning string `json:"political_leaning,omitempty"`
	Viewpoint        string `json:"viewpoint"`
}

// Synthesis is a cross-source summary of a news story: the facts the
// sources agree on, plus how each of them individually frames it.
type Synthesis struct {
	Summary      string            `json:"summary"`
	Perspectives []SourceViewpoint `json:"perspectives"`
}

type synthesisResponse struct {
	Summary      string `json:"summary"`
	Perspectives []struct {
		Source    string `json:"source"`
		Viewpoint string `json:"viewpoint"`
	} `json:"perspectives"`
}

// SynthesizeArticles takes several articles covering the same news story
// (typically gathered by a shared keyword) and asks the model for a
// neutral factual summary plus an explicit, per-source breakdown of how
// each outlet frames the story - the angle taken, what is emphasized or
// left out - rather than just restating each source's known leaning.
func SynthesizeArticles(articles []models.Article) (Synthesis, error) {
	if len(articles) == 0 {
		return Synthesis{}, fmt.Errorf("ia: no articles to synthesize")
	}

	leaningBySource := make(map[string]string, len(articles))
	var b strings.Builder
	b.WriteString(`
Tu es un assistant de synthèse d'actualité. Voici plusieurs contenus traitant
du même sujet, chacun précédé de sa source, du type de source et de son
orientation politique indicative. Les types de source sont :
- media : article d'un média, rédigé par une rédaction ;
- official : annonce officielle d'une institution (parlement, ministère,
  organisme public). C'est une source primaire, mais elle présente les faits
  selon le point de vue de l'institution ;
- social : publication d'utilisateurs sur un réseau social. Elle reflète
  des réactions et des opinions, et ses affirmations ne sont pas vérifiées ;
- party : déclaration d'un parti politique. Elle donne la position du parti
  de première main, mais elle est partisane par nature.

Ta tâche :
1. Rédige une synthèse neutre et factuelle des événements communs à ces
   articles (8 phrases au plus), sans prendre parti.
2. Pour chaque source distincte, explique en 1 à 2 phrases comment ELLE
   traite l'information : angle choisi, éléments mis en avant ou passés
   sous silence, vocabulaire employé. Appuie-toi sur le contenu réel des
   articles, ne te contente pas de répéter l'orientation politique indiquée.
3. Ne présente jamais comme un fait établi une affirmation qui ne vient que
   d'une source de type "social" ou "party" : attribue-la explicitement
   (« selon tel parti... »).
4. N'utilise QUE les informations présentes dans les contenus ci-dessous :
   n'ajoute aucun fait, nom, chiffre ou événement qui n'y figure pas. Si
   les contenus sont courts, fais une synthèse courte.
5. Lis attentivement chaque titre : les expressions imagées ou ironiques
   (« manger son chapeau », « enterrer ses ambitions »...) ont un sens
   figuré, ne les prends pas au pied de la lettre et n'inverse pas leur
   sens (renoncer n'est pas annoncer).

Réponds UNIQUEMENT en JSON valide au format :
{
  "summary": "synthèse neutre des faits",
  "perspectives": [
    {"source": "Nom de la source", "viewpoint": "comment cette source traite l'information"}
  ]
}

Articles :
`)

	for i, article := range articles {
		leaningBySource[article.Source] = article.PoliticalLeaning
		sourceType := article.SourceType
		if sourceType == "" {
			sourceType = "media"
		}
		fmt.Fprintf(&b, "%d. [%s - %s - %s] Titre : %s\n   Description : %s\n\n",
			i+1, article.Source, sourceType, article.PoliticalLeaning, article.Title, article.Description)
	}

	var parsed synthesisResponse
	if err := askWithFallback(5*time.Minute, b.String(), 16000, anthropic.BetaOutputConfigEffortMedium, &parsed); err != nil {
		return Synthesis{}, err
	}

	result := Synthesis{
		Summary:      strings.TrimSpace(parsed.Summary),
		Perspectives: make([]SourceViewpoint, 0, len(parsed.Perspectives)),
	}
	for _, p := range parsed.Perspectives {
		result.Perspectives = append(result.Perspectives, SourceViewpoint{
			Source:           p.Source,
			PoliticalLeaning: leaningBySource[p.Source],
			Viewpoint:        strings.TrimSpace(p.Viewpoint),
		})
	}

	return result, nil
}
