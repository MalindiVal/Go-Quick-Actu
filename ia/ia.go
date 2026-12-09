// Package ia analyzes article content (keywords, topic classification) and
// synthesizes multi-source coverage of a news story. By default it uses
// only a local model served by Ollama; Claude and OpenAI are opt-in (see
// providerChain).
package ia

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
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
// primary one ("local" by default, or "claude"/"openai").
//
// By default only the local model is used: no content leaves the machine,
// even when a cloud API key is present in the environment. Cloud models
// are added as fallbacks only with IA_FALLBACK=true, and then only those
// whose API key is configured.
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

	if !cloudFallback() {
		return chain
	}
	if primary != "claude" && os.Getenv("ANTHROPIC_API_KEY") != "" {
		chain = append(chain, claudeProvider)
	}
	if primary != "openai" && os.Getenv("OPENAI_API_KEY") != "" {
		chain = append(chain, openaiProvider)
	}
	return chain
}

// cloudFallback reports whether IA_FALLBACK allows falling back to a cloud
// model when the primary one fails. Off unless explicitly enabled.
func cloudFallback() bool {
	on, _ := strconv.ParseBool(strings.TrimSpace(os.Getenv("IA_FALLBACK")))
	return on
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
	Topics   []string `json:"topics"`
}

// KeywordsPerArticle is how many keywords the model extracts from each
// article. Keywords are what GET /synthesis matches a query against, so
// more of them (people, places, organizations, themes) let more articles
// of the same story be gathered.
const KeywordsPerArticle = 10

// AnalyzeContent extracts KeywordsPerArticle keywords from content and
// classifies it into 1 to topics.MaxPerArticle of the known news types
// (topics.Topics), main type first, in a single model call. Types outside
// that fixed list are dropped rather than erroring: an article with no
// type is a tolerated outcome.
func AnalyzeContent(content string) (keywords []string, types []string, err error) {
	n := strconv.Itoa(KeywordsPerArticle)
	prompt := `
Tu es un assistant qui analyse un article de presse.
1. Extrais ` + n + ` mots-clés pertinents, du plus au moins important :
   - les personnes, lieux, organisations et événements nommés dans l'article ;
   - puis les thèmes abordés (ex. "budget", "réforme des retraites").
   Chaque mot-clé fait 1 à 3 mots, en minuscules sauf les noms propres,
   sans doublon ni synonyme d'un autre mot-clé.
2. Classe l'article dans 1 à ` + strconv.Itoa(topics.MaxPerArticle) + ` types de la liste
   ci-dessous, le principal en premier. N'ajoute un 2e ou 3e type que s'il
   correspond vraiment à l'article (ex. une série adaptée d'un jeu vidéo :
   "Télévision", "Gaming").

Types (utilise exactement ces noms) :
` + topicGuide + `

Réponds UNIQUEMENT en JSON valide au format :
{
  "keywords": ["mot-clé 1", "mot-clé 2", "...", "mot-clé ` + n + `"],
  "topics": ["type principal", "type secondaire éventuel"]
}

Article :
` + content

	var parsed analysisResponse
	// 5 minutes: on CPU, a local model busy with a synthesis or a digest
	// makes the analysis wait its turn.
	if err := askWithFallback(5*time.Minute, prompt, 4096, anthropic.BetaOutputConfigEffortLow, &parsed); err != nil {
		return nil, nil, err
	}

	types = topics.Normalize(parsed.Topics)
	if len(types) < len(parsed.Topics) {
		log.Printf("model returned types %q, kept %q", parsed.Topics, types)
	}

	return normalizeKeywords(parsed.Keywords), types, nil
}

// normalizeKeywords trims the model's keywords and drops empty ones and
// duplicates (case-insensitive), keeping order and at most
// KeywordsPerArticle: a small model does not always respect the count.
func normalizeKeywords(raw []string) []string {
	out := make([]string, 0, KeywordsPerArticle)
	seen := map[string]bool{}
	for _, k := range raw {
		k = strings.Join(strings.Fields(k), " ")
		key := strings.ToLower(k)
		if k == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, k)
		if len(out) == KeywordsPerArticle {
			break
		}
	}
	return out
}

// topicDescriptions helps the model tell close types apart. Every type of
// topics.Topics should have one (topicGuide falls back to the bare name).
var topicDescriptions = map[string]string{
	"Politique":       "vie politique, gouvernement, élections, partis, Parlement",
	"Économie":        "entreprises, emploi, budget, finances, prix, consommation",
	"International":   "actualité des autres pays, relations internationales, conflits",
	"Société":         "éducation, justice, logement, transports, faits de société",
	"Santé":           "médecine, hôpital, maladies, santé publique",
	"Sciences & Tech": "recherche, espace, numérique, intelligence artificielle",
	"Environnement":   "climat, écologie, énergie, biodiversité, météo extrême",
	"Sport":           "compétitions, clubs, athlètes, résultats",
	"Faits divers":    "accidents, crimes, délits, drames",
	"Insolite":        "histoires étonnantes, curieuses ou amusantes",
	"Divertissement":  "musique, spectacles, livres, festivals, loisirs",
	"Gaming":          "jeux vidéo, consoles, e-sport",
	"Cinéma":          "films, sorties en salle, acteurs dans leurs rôles, festivals de cinéma",
	"Télévision":      "émissions, séries, audiences, chaînes, plateformes de streaming",
	"People":          "vie privée des célébrités : couples, naissances, décès, polémiques",
}

var topicGuide = func() string {
	var b strings.Builder
	for _, t := range topics.Topics {
		if d, ok := topicDescriptions[t]; ok {
			fmt.Fprintf(&b, "- %s : %s\n", t, d)
		} else {
			fmt.Fprintf(&b, "- %s\n", t)
		}
	}
	return b.String()
}()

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
  de première main, mais elle est partisane par nature ;
- ngo : publication d'une association ou d'une ONG (droits humains,
  environnement, aide humanitaire...). Elle apporte des constats de terrain
  et des rapports, mais elle défend une cause.

Ta tâche :
1. Rédige une synthèse neutre et factuelle des événements communs à ces
   articles (8 phrases au plus), sans prendre parti.
2. Pour chaque source distincte, explique en 1 à 2 phrases comment ELLE
   traite l'information : angle choisi, éléments mis en avant ou passés
   sous silence, vocabulaire employé. Appuie-toi sur le contenu réel des
   articles, ne te contente pas de répéter l'orientation politique indiquée.
3. Ne présente jamais comme un fait établi une affirmation qui ne vient que
   d'une source de type "social", "party" ou "ngo" : attribue-la explicitement
   (« selon tel parti... », « selon telle association... »).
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
