package ia

import (
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// Work is the film, series or video game an article is mainly about.
type Work struct {
	Kind          string // "film", "series" or "game"
	Title         string // as written in the article
	OriginalTitle string // original title when the model knows it, else ""
	Year          int    // release year, 0 if unknown
}

type workResponse struct {
	Kind          string `json:"kind"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	Year          int    `json:"year"`
}

// ExtractWork asks the model which single film, series or video game an
// article is mainly about. found is false for an article about several
// works, a person, an industry or an event (box-office, festival, console
// launch...): its ratings would describe something else.
func ExtractWork(title, description string) (w Work, found bool, err error) {
	prompt := `
Tu analyses un article de presse culturelle. Indique l'œuvre UNIQUE dont il
parle principalement : un film, une série ou un jeu vidéo.

Réponds "kind": "none" si l'article ne porte pas sur UNE œuvre précise : un
classement ou plusieurs œuvres, une personne, une entreprise, une console,
un festival, le box-office en général, une émission de télé-réalité ou
d'actualité, un événement sportif.

- "kind" : "film", "series", "game" ou "none" ;
- "title" : le titre tel qu'écrit dans l'article, sans numéro d'épisode ni
  de saison ;
- "original_title" : le titre original (souvent anglais) si tu le connais
  avec certitude, sinon "" ;
- "year" : l'année de sortie SEULEMENT si elle est écrite dans l'article,
  sinon 0. Ne la devine pas.

Réponds UNIQUEMENT en JSON valide :
{"kind": "film", "title": "…", "original_title": "…", "year": 0}

Article :
` + title + "\n\n" + description

	var r workResponse
	if err := askWithFallback(3*time.Minute, prompt, 1024, anthropic.BetaOutputConfigEffortLow, &r); err != nil {
		return Work{}, false, err
	}
	w = Work{
		Kind:          strings.ToLower(strings.TrimSpace(r.Kind)),
		Title:         strings.Join(strings.Fields(r.Title), " "),
		OriginalTitle: strings.Join(strings.Fields(r.OriginalTitle), " "),
		Year:          r.Year,
	}
	if w.Kind != "film" && w.Kind != "series" && w.Kind != "game" || w.Title == "" {
		return Work{}, false, nil
	}
	if strings.EqualFold(w.OriginalTitle, w.Title) {
		w.OriginalTitle = ""
	}
	if w.Year < 1900 || w.Year > time.Now().Year()+5 {
		w.Year = 0
	}
	return w, true, nil
}
