package ia

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/anthropics/anthropic-sdk-go"

	"goquickactu/models"
	"goquickactu/topics"
)

// maxDigestDescriptionRunes keeps each article short in a digest prompt,
// which can hold dozens of them: the title and the start of the
// description are enough to group and summarize stories.
const maxDigestDescriptionRunes = 300

// DigestSource is one outlet that covered a story in a Digest.
type DigestSource struct {
	Name             string `json:"name"`
	Type             string `json:"type,omitempty"`
	PoliticalLeaning string `json:"political_leaning,omitempty"`
}

// DigestArticle is one article a Digest story is based on.
type DigestArticle struct {
	Title  string `json:"title"`
	Link   string `json:"link"`
	Source string `json:"source"`
	Image  string `json:"image,omitempty"`
}

// Importance rates a story relative to the other stories of the same
// Digest. Score (0-100) blends three signals:
//   - the model's editorial judgment of the event's scope (50%);
//   - coverage: how many distinct sources report it, relative to the most
//     covered story of the digest (35%);
//   - diversity: how many kinds of source (media, official, party,
//     social, ngo) report it (15%).
//
// Only the first comes from the model; the other two are counted from the
// articles, so a small model's misjudgment cannot rank a story alone.
type Importance struct {
	Rank        int    `json:"rank"`
	Level       int    `json:"level"`
	Label       string `json:"label"`
	Score       int    `json:"score"`
	ModelRating int    `json:"model_rating"`
	SourceCount int    `json:"source_count"`
	SourceKinds int    `json:"source_kinds"`
}

// importanceLabels maps a Level (1-5) to its label.
var importanceLabels = map[int]string{
	5: "Majeure",
	4: "Importante",
	3: "Notable",
	2: "Secondaire",
	1: "Mineure",
}

// sourceKindsCount is the number of kinds of source (media, official,
// party, social, ngo), the maximum diversity a story can have.
const sourceKindsCount = 5

// DigestStory is one news event of a Digest, possibly covered by several
// sources.
type DigestStory struct {
	Title      string          `json:"title"`
	Topics     []string        `json:"topics"`
	Importance Importance      `json:"importance"`
	Summary    string          `json:"summary"`
	Sources    []DigestSource  `json:"sources"`
	Articles   []DigestArticle `json:"articles"`
	// Image illustrates the story: the picture of one of its articles,
	// from the press first. "" if none has one.
	Image string `json:"image,omitempty"`
	// Work is the film, series or game the story is about, with its
	// scores, when one of its articles has one.
	Work *models.Work `json:"work,omitempty"`
}

// Digest is a news roundup: a short overview, then the main stories of a
// set of articles, each grouping the articles that cover it.
type Digest struct {
	Overview string        `json:"overview"`
	Stories  []DigestStory `json:"stories"`
}

type digestResponse struct {
	Overview string `json:"overview"`
	Stories  []struct {
		Title      string `json:"title"`
		Importance int    `json:"importance"`
		Summary    string `json:"summary"`
		Articles   []int  `json:"articles"`
	} `json:"stories"`
}

// Summarize builds a Digest of articles: it groups the articles covering
// the same event and keeps the maxStories most important events. context
// tells the model what the roundup is about (a period, a topic...).
//
// The model refers to articles by their number in the prompt rather than
// by source name, so sources and links in the result always come from
// the database, never from the model's text.
//
// background are earlier summaries of some of these stories, given as mere
// context.
func Summarize(articles []models.Article, maxStories int, context string, background ...Background) (Digest, error) {
	if len(articles) == 0 {
		return Digest{}, fmt.Errorf("ia: no articles to summarize")
	}

	var b strings.Builder
	fmt.Fprintf(&b, `
Tu es un rédacteur en chef qui prépare un résumé de l'actualité : %s.
Voici des contenus numérotés, chacun précédé de sa source et du type de
source :
- media : article d'un média ;
- official : annonce officielle d'une institution, qui présente les faits
  selon son point de vue ;
- social : publication sur un réseau social, non vérifiée ;
- party : déclaration d'un parti politique, partisane par nature ;
- ngo : publication d'une association ou d'une ONG, qui défend une cause.

Ta tâche :
1. Regroupe les contenus qui traitent du même événement.
2. Garde au plus %d événements, les plus importants : privilégie ceux
   couverts par plusieurs sources et ceux d'intérêt général.
3. Pour chaque événement, donne un titre court et neutre, un
   résumé de 2 à 3 phrases, et les numéros de TOUS les contenus qui en
   parlent.
4. Note l'importance de chaque événement de 1 à 5, selon sa portée :
   5 = majeur (national ou international, conséquences pour beaucoup de
   gens), 4 = important, 3 = notable, 2 = secondaire, 1 = anecdotique ou
   local. Compare les événements entre eux : ils ne peuvent pas tous être
   majeurs.
5. Écris un aperçu de 2 phrases sur l'ensemble.

Règles :
- N'utilise QUE les informations présentes dans les contenus : n'ajoute
  aucun fait, nom, chiffre ou événement qui n'y figure pas. Ne complète
  pas les dates : « samedi » reste « samedi ».
- Une affirmation qui ne vient que d'une source "social", "party" ou
  "ngo" doit être attribuée (« selon tel parti... », « selon telle
  association... »), jamais présentée comme un fait.
- Les expressions imagées ou ironiques ont un sens figuré : ne les prends
  pas au pied de la lettre et n'inverse pas leur sens.

Réponds UNIQUEMENT en JSON valide au format :
{
  "overview": "aperçu en 2 phrases",
  "stories": [
    {"title": "titre", "importance": 3, "summary": "résumé", "articles": [1, 4]}
  ]
}

Contenus :
`, context, maxStories)

	for i, a := range articles {
		sourceType := a.SourceType
		if sourceType == "" {
			sourceType = "media"
		}
		fmt.Fprintf(&b, "%d. [%s - %s] %s\n   %s\n\n",
			i+1, a.Source, sourceType, a.Title, shorten(a.Description, maxDigestDescriptionRunes))
	}
	b.WriteString(backgroundPrompt(background))

	var parsed digestResponse
	if err := askWithFallback(5*time.Minute, b.String(), 8192, anthropic.BetaOutputConfigEffortMedium, &parsed); err != nil {
		return Digest{}, err
	}

	checkDates := dateChecker(articles)
	result := Digest{
		Overview: checkDates(strings.TrimSpace(parsed.Overview)),
		Stories:  make([]DigestStory, 0, len(parsed.Stories)),
	}
	for _, s := range parsed.Stories {
		story := DigestStory{
			Title:      strings.TrimSpace(s.Title),
			Summary:    checkDates(strings.TrimSpace(s.Summary)),
			Importance: Importance{ModelRating: min(max(s.Importance, 1), 5)},
		}
		kinds := map[string]bool{}
		imageKind := ""
		var storyTypes [][]string
		seenArticle := map[int]bool{}
		seenSource := map[string]bool{}
		for _, n := range s.Articles {
			// Ignore numbers the model made up or repeated.
			if n < 1 || n > len(articles) || seenArticle[n] {
				continue
			}
			seenArticle[n] = true
			a := articles[n-1]
			story.Articles = append(story.Articles, DigestArticle{Title: a.Title, Link: a.Link, Source: a.Source, Image: a.Image})
			if story.Work == nil && a.Work != nil && len(a.Work.Ratings) > 0 {
				story.Work = a.Work
			}
			if a.Image != "" && (story.Image == "" || (imageKind != "media" && a.SourceType == "media")) {
				story.Image, imageKind = a.Image, a.SourceType
			}
			kind := a.SourceType
			if kind == "" {
				kind = "media"
			}
			kinds[kind] = true
			storyTypes = append(storyTypes, a.Topics)
			if !seenSource[a.Source] {
				seenSource[a.Source] = true
				story.Sources = append(story.Sources, DigestSource{Name: a.Source, Type: a.SourceType, PoliticalLeaning: a.PoliticalLeaning})
			}
		}
		// A story tied to no real article cannot be checked: drop it.
		if len(story.Articles) == 0 || story.Summary == "" {
			continue
		}
		story.Importance.SourceCount = len(story.Sources)
		story.Importance.SourceKinds = len(kinds)
		story.Topics = mainTypes(storyTypes)
		result.Stories = append(result.Stories, story)
	}

	if len(result.Stories) == 0 {
		return Digest{}, fmt.Errorf("ia: the model returned no usable story")
	}
	rankByImportance(result.Stories)
	return result, nil
}

// rankByImportance computes each story's Importance relative to the
// others (see Importance), then sorts stories from most to least
// important.
func rankByImportance(stories []DigestStory) {
	maxSources := 1
	for _, s := range stories {
		maxSources = max(maxSources, s.Importance.SourceCount)
	}

	for i := range stories {
		imp := &stories[i].Importance
		model := float64(imp.ModelRating-1) / 4
		coverage := float64(imp.SourceCount) / float64(maxSources)
		diversity := float64(imp.SourceKinds) / sourceKindsCount
		imp.Score = int(math.Round(100 * (0.5*model + 0.35*coverage + 0.15*diversity)))
		imp.Level = min(5, 1+imp.Score/20)
		imp.Label = importanceLabels[imp.Level]
	}

	sort.SliceStable(stories, func(i, j int) bool {
		return stories[i].Importance.Score > stories[j].Importance.Score
	})
	for i := range stories {
		stories[i].Importance.Rank = i + 1
	}
}

func shorten(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:max])) + "…"
}

// mainTypes returns the types of a story from the types of its articles:
// the most frequent first (an article's main type counts double), at most
// topics.MaxPerArticle. The types come from each article's analysis, not
// from the model's roundup, so they always belong to the taxonomy.
func mainTypes(articleTypes [][]string) []string {
	score := map[string]int{}
	var order []string
	for _, types := range articleTypes {
		for i, t := range types {
			if _, ok := score[t]; !ok {
				order = append(order, t)
			}
			if i == 0 {
				score[t] += 2
			} else {
				score[t]++
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return score[order[i]] > score[order[j]] })
	if len(order) > topics.MaxPerArticle {
		order = order[:topics.MaxPerArticle]
	}
	if order == nil {
		order = []string{}
	}
	return order
}
