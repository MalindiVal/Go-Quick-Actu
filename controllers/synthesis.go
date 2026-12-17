package controllers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/ia"
	"goquickactu/internal/aicache"
	"goquickactu/internal/background"
	"goquickactu/internal/keywords"
	"goquickactu/models"
	"goquickactu/parlement"
)

const (
	defaultSynthesisLimit = 8
	maxSynthesisLimit     = 20
	// maxSynthesisLaws bounds the bills shown, and given to the model,
	// with a synthesis.
	maxSynthesisLaws = 3
)

// GetSynthesis builds a cross-source synthesis of the news story matching
// a keyword: a neutral summary of the shared facts, plus how each source
// covering it frames the story.
//
// GET /synthesis?keyword=xxx&limit=8
func GetSynthesis(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'keyword' est requis"})
		return
	}

	limit := defaultSynthesisLimit
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'limit' doit être un entier positif"})
			return
		}
		limit = parsed
	}
	if limit > maxSynthesisLimit {
		limit = maxSynthesisLimit
	}

	articles, err := articledao.GetArticlesByKeyword(keyword, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(articles) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "aucun article trouvé pour ce mot-clé"})
		return
	}

	response, err := aicache.Get(keywordKey(keyword, limit), aicache.Fingerprint(articles), synthesisPolicy,
		func() (keywordSynthesis, error) { return synthesizeKeyword(keyword, articles) })
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response.Keyword = keyword // the stored one may differ in case
	response.Definitions = definitionsOf(keyword, response.ArticlesUsed)
	c.JSON(http.StatusOK, response)
}

// synthesisPolicy: new articles replace a synthesis after 30 minutes at
// the earliest, and one older than a day is no longer news.
var synthesisPolicy = aicache.Policy{RefreshAfter: 30 * time.Minute, MaxStale: 24 * time.Hour}

// keywordSynthesis is the answer of GET /synthesis.
type keywordSynthesis struct {
	Keyword      string           `json:"keyword"`
	SourcesCount int              `json:"sources_count"`
	ArticlesUsed []models.Article `json:"articles_used"`
	Synthesis    ia.Synthesis     `json:"synthesis"`
	Votes        []parlement.Law  `json:"votes"`
	Warning      string           `json:"warning,omitempty"`
	// Definitions of the keyword and of those of the articles, by lower
	// case keyword. Read at each request: they may come after the
	// synthesis was stored.
	Definitions map[string]keywords.Definition `json:"definitions,omitempty"`
}

// definitionsOf returns the known definitions of keyword and of the
// keywords of articles. They are optional: an error only hides them.
func definitionsOf(keyword string, articles []models.Article) map[string]keywords.Definition {
	names := []string{keyword}
	for _, a := range articles {
		names = append(names, a.Keywords...)
	}
	found, err := keywords.Find(names)
	if err != nil {
		log.Printf("keywords: %v", err)
	}
	return found
}

func keywordKey(keyword string, limit int) string {
	return "keyword:" + strconv.Itoa(limit) + ":" + strings.ToLower(strings.TrimSpace(keyword))
}

func synthesizeKeyword(keyword string, articles []models.Article) (keywordSynthesis, error) {
	// Bills voted on in Parliament whose title matches the keyword.
	laws := parlement.Search(keyword, maxSynthesisLaws)

	if _, err := keywords.Define([]string{keyword}); err != nil {
		log.Printf("keywords: defining %q: %v", keyword, err)
	}

	synthesis, err := ia.SynthesizeArticles(articles, parlement.Facts(laws), background.For(keyword, articles)...)
	if err != nil {
		return keywordSynthesis{}, err
	}

	distinct := make(map[string]bool, len(articles))
	for _, a := range articles {
		distinct[a.Source] = true
	}

	response := keywordSynthesis{
		Keyword:      keyword,
		SourcesCount: len(distinct),
		ArticlesUsed: articles,
		Synthesis:    synthesis,
		Votes:        laws,
	}
	if len(distinct) < 2 {
		response.Warning = "une seule source traite ce sujet : la synthèse ne permet pas de comparer les points de vue"
	}
	return response, nil
}

// warmKeyword writes the default synthesis of keyword ahead of a visit.
func warmKeyword(keyword string) error {
	articles, err := articledao.GetArticlesByKeyword(keyword, defaultSynthesisLimit)
	if err != nil || len(articles) == 0 {
		return err
	}
	return aicache.Warm(keywordKey(keyword, defaultSynthesisLimit), aicache.Fingerprint(articles),
		func() (keywordSynthesis, error) { return synthesizeKeyword(keyword, articles) })
}
