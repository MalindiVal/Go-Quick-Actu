// Package parlement collects the public votes of the French Parliament on
// whole bills ("vote sur l'ensemble" of a projet or proposition de loi):
// those of the Assemblée nationale, from its open data, and those of the
// Sénat, from its public pages. Amendments and articles are left out: the
// final vote on a text is the one that tells how each group stands on it.
//
// The votes of both chambers on the same bill are gathered into one Law,
// matched on the bill's title. They are kept in memory and refreshed in the
// background (Start), covering the current parliamentary session and the
// previous one.
package parlement

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Chambers.
const (
	Assemblee = "assemblee"
	Senat     = "senat"
)

// Positions of a group.
const (
	For     = "pour"
	Against = "contre"
	Abstain = "abstention"
	Split   = "partagé"
)

// GroupVote is how one political group voted.
type GroupVote struct {
	Name string `json:"name"`
	// Short is the group's usual abbreviation, "" if unknown.
	Short      string `json:"short,omitempty"`
	Members    int    `json:"members"`
	For        int    `json:"pour"`
	Against    int    `json:"contre"`
	Abstention int    `json:"abstention"`
	NonVoting  int    `json:"non_votants"`
	// Position is the group's majority position: For, Against, Abstain,
	// or Split when two of them tie.
	Position string `json:"position"`
}

// Vote is one chamber's vote on a whole bill.
type Vote struct {
	Chamber string `json:"chamber"`
	Number  int    `json:"number"`
	Date    string `json:"date"` // YYYY-MM-DD
	// Stage is the reading ("première lecture", "texte de la commission
	// mixte paritaire"...), "" when the chamber does not say.
	Stage      string      `json:"stage,omitempty"`
	Adopted    bool        `json:"adopted"`
	Voters     int         `json:"votants"`
	For        int         `json:"pour"`
	Against    int         `json:"contre"`
	Abstention int         `json:"abstention"`
	NonVoting  int         `json:"non_votants"`
	Groups     []GroupVote `json:"groups"`
	// URL is the vote's official page.
	URL string `json:"url"`
	// bill is the title of the bill voted on, the Law's title.
	bill string
}

// Law is a bill and the votes of both chambers on it, oldest first.
type Law struct {
	Title    string `json:"title"`
	LastDate string `json:"last_date"`
	Votes    []Vote `json:"votes"`
	key      string
}

// userAgent identifies the application to the Parliament's servers.
const userAgent = "Mozilla/5.0 (compatible; GoQuickActu/1.0; +https://github.com/MalindiVal/Go-Quick-Actu)"

var client = &http.Client{Timeout: 3 * time.Minute}

var (
	mu        sync.RWMutex
	laws      []Law
	updatedAt time.Time
)

// refreshEvery is how often the votes are read again. Both chambers
// publish the day's votes within hours.
const refreshEvery = 6 * time.Hour

// Start loads the votes in the background, then refreshes them every
// refreshEvery. Until the first load ends, Laws returns nothing.
func Start() {
	go func() {
		for {
			refresh()
			time.Sleep(refreshEvery)
		}
	}()
}

func refresh() {
	start := time.Now()
	first, _ := sessionStart(start)
	since := first.AddDate(-1, 0, 0) // the previous session too

	var votes []Vote
	an, err := assemblee.load(since)
	if err != nil {
		log.Printf("parlement : Assemblée nationale : %v", err)
	}
	votes = append(votes, an...)
	sen, err := senat.load(since)
	if err != nil {
		log.Printf("parlement : Sénat : %v", err)
	}
	votes = append(votes, sen...)

	grouped := group(votes)
	mu.Lock()
	// A chamber that failed keeps its previous votes rather than vanish.
	if len(an) == 0 || len(sen) == 0 {
		grouped = group(append(votes, keepChamber(laws, len(an) == 0, len(sen) == 0)...))
	}
	laws = grouped
	updatedAt = time.Now()
	mu.Unlock()
	log.Printf("parlement : %d lois, %d votes de l'Assemblée et %d du Sénat (%s)",
		len(grouped), len(an), len(sen), time.Since(start).Round(time.Second))
}

// keepChamber returns the votes of the chambers asked for among laws.
func keepChamber(laws []Law, assemblee, senat bool) []Vote {
	var out []Vote
	for _, l := range laws {
		for _, v := range l.Votes {
			if (assemblee && v.Chamber == Assemblee) || (senat && v.Chamber == Senat) {
				out = append(out, v)
			}
		}
	}
	return out
}

// sessionStart returns the first day of the ordinary session under way
// (sessions open on the first working day of October) and its year.
func sessionStart(now time.Time) (time.Time, int) {
	year := now.Year()
	if now.Month() < time.October {
		year--
	}
	return time.Date(year, time.October, 1, 0, 0, 0, 0, time.UTC), year
}

// group gathers the votes into laws, most recently voted first.
func group(votes []Vote) []Law {
	byKey := map[string]*Law{}
	var order []string
	for _, v := range votes {
		k := lawKey(v.bill)
		l, ok := byKey[k]
		if !ok {
			l = &Law{Title: v.bill, key: k}
			byKey[k] = l
			order = append(order, k)
		}
		l.Votes = append(l.Votes, v)
	}
	out := make([]Law, 0, len(order))
	for _, k := range order {
		l := byKey[k]
		sort.SliceStable(l.Votes, func(i, j int) bool {
			if l.Votes[i].Date != l.Votes[j].Date {
				return l.Votes[i].Date < l.Votes[j].Date
			}
			return l.Votes[i].Chamber < l.Votes[j].Chamber
		})
		l.LastDate = l.Votes[len(l.Votes)-1].Date
		out = append(out, *l)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastDate > out[j].LastDate })
	return out
}

// Laws returns every law, most recently voted first, and when the votes
// were last read (zero before the first load).
func Laws() ([]Law, time.Time) {
	mu.RLock()
	defer mu.RUnlock()
	return laws, updatedAt
}

// Search returns the laws whose title has every word of query at the start
// of one of its words ("retraite" finds "retraites"; case and accents
// ignored), most recently voted first, at most limit.
func Search(query string, limit int) []Law {
	words := strings.Fields(key(query))
	all, _ := Laws()
	var out []Law
	for _, l := range all {
		if containsAll(l.key, words) {
			out = append(out, l)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}

func containsAll(s string, words []string) bool {
	padded := " " + s
	for _, w := range words {
		if !strings.Contains(padded, " "+w) {
			return false
		}
	}
	return len(words) > 0
}

// textNumber is the number of a law cited in a title ("loi organique
// n° 2001-692 du 1er août 2001"), which one chamber writes and the other
// does not.
var textNumber = regexp.MustCompile(` n \d+ \d+\b`)

// lawKey is the key that matches the titles of the same bill in both
// chambers.
func lawKey(title string) string {
	return strings.TrimSpace(textNumber.ReplaceAllString(" "+key(title), ""))
}

var stripMarks = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// key normalizes a title for matching: lower case, no accents, words of
// letters and digits separated by single spaces.
func key(s string) string {
	s, _, _ = transform.String(stripMarks, strings.ToLower(s))
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

var (
	// ensemble is the start of the title of a vote on a whole text.
	ensemble = regexp.MustCompile(`(?i)^(?:sur\s+)?l['’]ensemble\s+(?:du\s+|de\s+la\s+|de\s+l['’]\s*)`)
	// cmp is the Sénat's wording for the final text of a joint committee.
	cmp = regexp.MustCompile(`(?i)^texte\s+élaboré\s+par\s+la\s+commission\s+mixte\s+paritaire\s+sur\s+(?:le\s+|la\s+|l['’]\s*)`)
	// stageSuffix is the reading in parentheses at the end of an
	// Assemblée title: "(première lecture)".
	stageSuffix = regexp.MustCompile(`\s*\(([^()]*)\)\s*\.?\s*$`)
	// bill is what a law title starts with once cleaned.
	billStart = regexp.MustCompile(`(?i)^(?:projet|proposition)\s+de\s+loi\b`)
	// partial is a vote on one part of a budget bill only.
	partial = regexp.MustCompile(`(?i)^(?:première|seconde|deuxième|troisième|quatrième)\s+partie\b`)
)

// parseTitle reads the title of a vote. ok is false when it is not a vote
// on a whole bill (an amendment, an article, a resolution, one part of a
// budget...). The bill's title starts with a capital letter.
func parseTitle(title string) (bill, stage string, ok bool) {
	t := strings.Join(strings.Fields(title), " ")
	loc := ensemble.FindStringIndex(t)
	if loc == nil {
		return "", "", false
	}
	t = t[loc[1]:]
	if partial.MatchString(t) {
		return "", "", false
	}
	if m := cmp.FindStringIndex(t); m != nil {
		t, stage = t[m[1]:], "texte de la commission mixte paritaire"
	}
	if m := stageSuffix.FindStringSubmatchIndex(t); m != nil {
		if s := strings.TrimSpace(t[m[2]:m[3]]); stage == "" {
			stage = s
		}
		t = t[:m[0]]
	}
	t = strings.TrimRight(strings.TrimSpace(t), ". ")
	if !billStart.MatchString(t) {
		return "", "", false
	}
	return capitalize(t), stage, true
}

// capitalize puts the first letter of s in upper case.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// position returns a group's majority position.
func position(forN, against, abstain int) string {
	switch {
	case forN > against && forN > abstain:
		return For
	case against > forN && against > abstain:
		return Against
	case abstain > forN && abstain > against:
		return Abstain
	default:
		return Split
	}
}

// get downloads a page or file, at most limit bytes. When modified is not
// zero, a 304 answer returns (nil, nil).
func get(ctx context.Context, url string, limit int64, modified string) (body []byte, lastModified string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	if modified != "" {
		req.Header.Set("If-Modified-Since", modified)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, modified, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%s : HTTP %d", url, resp.StatusCode)
	}
	body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("%s : plus de %d octets", url, limit)
	}
	return body, resp.Header.Get("Last-Modified"), nil
}

// chamberNames are the chambers' names in sentences.
var chamberNames = map[string]string{Assemblee: "Assemblée nationale", Senat: "Sénat"}

// Facts describes each vote of laws in one sentence, for the model:
// "Assemblée nationale, 24/11/2026, première lecture : « Projet de loi... »
// adopté par 231 voix pour, 111 contre et 3 abstentions. Pour : LR, UC.
// Contre : SER."
func Facts(laws []Law) []string {
	var out []string
	for _, l := range laws {
		for _, v := range l.Votes {
			var b strings.Builder
			b.WriteString(chamberNames[v.Chamber])
			if d, err := time.Parse("2006-01-02", v.Date); err == nil {
				b.WriteString(", " + d.Format("02/01/2006"))
			}
			if v.Stage != "" {
				b.WriteString(", " + v.Stage)
			}
			result := "rejeté"
			if v.Adopted {
				result = "adopté"
			}
			fmt.Fprintf(&b, " : « %s » %s par %d voix pour, %d contre et %d abstentions.",
				l.Title, result, v.For, v.Against, v.Abstention)
			for _, pos := range []string{For, Against, Abstain, Split} {
				var names []string
				for _, g := range v.Groups {
					if g.Position == pos && g.For+g.Against+g.Abstention > 0 {
						names = append(names, g.label())
					}
				}
				if len(names) > 0 {
					fmt.Fprintf(&b, " %s : %s.", positionLabels[pos], strings.Join(names, ", "))
				}
			}
			out = append(out, b.String())
		}
	}
	return out
}

var positionLabels = map[string]string{
	For:     "Groupes majoritairement pour",
	Against: "Groupes majoritairement contre",
	Abstain: "Groupes majoritairement abstentionnistes",
	Split:   "Groupes partagés",
}

// label names a group by its abbreviation and name: "RN (Rassemblement
// National)", or its name alone when it has no abbreviation.
func (g GroupVote) label() string {
	if g.Short == "" {
		return g.Name
	}
	return g.Short + " (" + g.Name + ")"
}
