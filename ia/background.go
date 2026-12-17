package ia

import (
	"fmt"
	"strings"
	"time"
)

// Background is a summary written earlier about the same story, given to
// the model as context for a new one.
type Background struct {
	Date    time.Time
	Title   string
	Summary string
}

// maxBackgroundRunes bounds each earlier summary in a prompt.
const maxBackgroundRunes = 500

// backgroundPrompt is the part of a prompt that gives the earlier
// summaries; "" when there are none. They come from the model itself, so
// the articles always prevail: a past mistake must not become a fact.
func backgroundPrompt(background []Background) string {
	if len(background) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`
Contexte : résumés déjà publiés sur ce site, écrits plus tôt à partir
d'autres articles. Ce ne sont PAS des contenus à résumer.
- Sers-t'en seulement pour situer les faits et montrer ce qui a changé. Si
  tu en reprends un élément, donne la date indiquée entre crochets.
- Les contenus ci-dessus priment : en cas de désaccord, ignore le contexte.
- Ne cite jamais le contexte comme une source et ne lui donne aucun numéro.
`)
	for _, p := range background {
		fmt.Fprintf(&b, "- [%s] %s : %s\n", p.Date.Format("02/01/2006"), p.Title, shorten(p.Summary, maxBackgroundRunes))
	}
	return b.String()
}
