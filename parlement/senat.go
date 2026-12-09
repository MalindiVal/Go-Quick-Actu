package parlement

import (
	"context"
	"fmt"
	"html"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The Sénat publishes its public votes as web pages only: one list per
// session (scrYYYY.html, YYYY being the year the session opened), and one
// page per vote with the result of each group. Its robots.txt allows them.
const (
	senatBase = "https://www.senat.fr/scrutin-public/"
	pageLimit = 4 << 20
	// pause between two vote pages, so as not to load the Sénat's site.
	pause = time.Second
)

// senatSource keeps the votes already read: a vote's result does not change
// once published, so each page is read only once.
type senatSource struct {
	mu   sync.Mutex
	done map[string]Vote // by page path, "2026/scr2026-161.html"
}

var senat = &senatSource{done: map[string]Vote{}}

func (s *senatSource) load(since time.Time) ([]Vote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, current := sessionStart(time.Now())
	var out []Vote
	var firstErr error
	for year := since.Year(); year <= current; year++ {
		votes, err := s.session(year)
		if err != nil {
			log.Printf("parlement : Sénat, session %d : %v", year, err)
			if firstErr == nil {
				firstErr = err
			}
		}
		out = append(out, votes...)
	}
	sinceDay := since.Format("2006-01-02")
	kept := out[:0]
	for _, v := range out {
		if v.Date >= sinceDay {
			kept = append(kept, v)
		}
	}
	return kept, firstErr
}

// session reads the votes on whole bills of the session opened in year.
func (s *senatSource) session(year int) ([]Vote, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	body, _, err := get(ctx, fmt.Sprintf("%sscr%d.html", senatBase, year), pageLimit, "")
	if err != nil {
		return nil, err
	}
	entries := parseSenatList(decode(body))

	var out []Vote
	for _, e := range entries {
		if v, ok := s.done[e.path]; ok {
			out = append(out, v)
			continue
		}
		time.Sleep(pause)
		page, _, err := get(ctx, senatBase+e.path, pageLimit, "")
		if err != nil {
			log.Printf("parlement : Sénat, scrutin %d : %v", e.number, err)
			continue
		}
		v, err := parseSenatVote(decode(page))
		if err != nil {
			log.Printf("parlement : Sénat, scrutin %d : %v", e.number, err)
			continue
		}
		v.Chamber, v.Number, v.Date, v.URL = Senat, e.number, e.date, senatBase+e.path
		v.bill, v.Stage = e.bill, e.stage
		s.done[e.path] = v
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

// decode reads the Sénat's pages, whose template is in UTF-8 but whose
// content is sometimes in Latin-1: every byte that does not start a valid
// UTF-8 sequence is taken as Latin-1.
func decode(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var sb strings.Builder
	sb.Grow(len(b))
	for len(b) > 0 {
		r, size := utf8.DecodeRune(b)
		if r == utf8.RuneError && size <= 1 {
			sb.WriteRune(rune(b[0]))
			b = b[1:]
			continue
		}
		sb.WriteRune(r)
		b = b[size:]
	}
	return sb.String()
}

var (
	tag    = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	spaces = regexp.MustCompile(`\s+`)
)

// text turns HTML into plain text on one line.
func text(h string) string {
	t := html.UnescapeString(tag.ReplaceAllString(h, " "))
	t = strings.ReplaceAll(t, " ", " ")
	t = strings.ReplaceAll(t, " ", " ")
	return strings.TrimSpace(spaces.ReplaceAllString(t, " "))
}

type senatEntry struct {
	path        string
	number      int
	date        string
	bill, stage string
}

var (
	listDay  = regexp.MustCompile(`list-group-subtitle">([^<]+)<`)
	listItem = regexp.MustCompile(`(?s)<a href="(\d{4}/scr\d{4}-(\d+)\.html)">Scrutin N&deg;\s*\d+</a>(.*?)</p>`)
	badge    = regexp.MustCompile(`(?s)<span class="badge[^"]*">.*?</span>`)
	frDate   = regexp.MustCompile(`(\d{1,2})(?:er)?\s+(\p{L}+)\s+(\d{4})`)
	months   = map[string]time.Month{
		"janvier": 1, "fevrier": 2, "mars": 3, "avril": 4, "mai": 5, "juin": 6, "juillet": 7,
		"aout": 8, "septembre": 9, "octobre": 10, "novembre": 11, "decembre": 12,
	}
)

// parseSenatList reads a session's list of votes and keeps those on a
// whole bill.
func parseSenatList(page string) []senatEntry {
	days := listDay.FindAllStringSubmatchIndex(page, -1)
	var out []senatEntry
	for _, m := range listItem.FindAllStringSubmatchIndex(page, -1) {
		// The day is the last subtitle before the item.
		day := ""
		for _, d := range days {
			if d[0] > m[0] {
				break
			}
			day = page[d[2]:d[3]]
		}
		date, ok := parseFrDate(text(day))
		if !ok {
			continue
		}
		title := text(badge.ReplaceAllString(page[m[6]:m[7]], ""))
		title = strings.TrimLeft(title, ": ")
		if i := strings.Index(title, " - consulter"); i >= 0 {
			title = title[:i]
		}
		bill, stage, ok := parseTitle(title)
		if !ok {
			continue
		}
		n, _ := strconv.Atoi(page[m[4]:m[5]])
		out = append(out, senatEntry{path: page[m[2]:m[3]], number: n, date: date, bill: bill, stage: stage})
	}
	return out
}

func parseFrDate(s string) (string, bool) {
	m := frDate.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	month, ok := months[key(m[2])]
	if !ok {
		return "", false
	}
	day, _ := strconv.Atoi(m[1])
	year, _ := strconv.Atoi(m[3])
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), true
}

var (
	resultRe     = regexp.MustCompile(`Le Sénat (n'a pas adopté|a adopté)`)
	votersRe     = regexp.MustCompile(`(\d+) votants`)
	forRe        = regexp.MustCompile(`(\d+) pour\b`)
	againstRe    = regexp.MustCompile(`(\d+) contre\b`)
	abstentionRe = regexp.MustCompile(`Abstentions? : (\d+)`)
	nonVotingRe  = regexp.MustCompile(`N'(?:a|ont) pas pris part au vote : (\d+)`)
	groupHead    = regexp.MustCompile(`(Groupe [^:]{2,150}?|Sénateurs ne figurant sur la liste d'aucun groupe|Réunion administrative[^:]{0,150}?) : (\d+) sénateurs?`)
	groupFor     = regexp.MustCompile(`Pour : (\d+)`)
	groupAgainst = regexp.MustCompile(`Contre : (\d+)`)
)

// parseSenatVote reads the result of a vote and of each group.
func parseSenatVote(page string) (Vote, error) {
	t := text(page)
	res := resultRe.FindStringSubmatchIndex(t)
	if res == nil {
		return Vote{}, fmt.Errorf("résultat introuvable")
	}
	head := t[res[0]:]
	byGroup := ""
	if i := strings.Index(head, "Analyse par groupes politiques"); i >= 0 {
		head, byGroup = head[:i], head[i:]
	}
	v := Vote{
		Adopted:    t[res[2]:res[3]] == "a adopté",
		Voters:     firstInt(votersRe, head),
		For:        firstInt(forRe, head),
		Against:    firstInt(againstRe, head),
		Abstention: firstInt(abstentionRe, head),
		NonVoting:  firstInt(nonVotingRe, head),
	}

	heads := groupHead.FindAllStringSubmatchIndex(byGroup, -1)
	for i, h := range heads {
		end := len(byGroup)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		block := byGroup[h[1]:end]
		name := senatGroupName(byGroup[h[2]:h[3]])
		members, _ := strconv.Atoi(byGroup[h[4]:h[5]])
		g := GroupVote{
			Name:       name,
			Short:      senatShort[key(name)],
			Members:    members,
			For:        firstInt(groupFor, block),
			Against:    firstInt(groupAgainst, block),
			Abstention: firstInt(abstentionRe, block),
			NonVoting:  firstInt(nonVotingRe, block),
		}
		g.Position = position(g.For, g.Against, g.Abstention)
		v.Groups = append(v.Groups, g)
	}
	if len(v.Groups) == 0 {
		return Vote{}, fmt.Errorf("aucun groupe trouvé")
	}
	sortGroups(v.Groups)
	return v, nil
}

func firstInt(re *regexp.Regexp, s string) int {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// senatGroupName drops "Groupe" and its article: "Groupe du Rassemblement
// Démocratique..." becomes "Rassemblement Démocratique...".
func senatGroupName(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "Sénateurs ne figurant") || strings.HasPrefix(s, "Réunion administrative") {
		return "Non inscrits"
	}
	s = strings.TrimPrefix(s, "Groupe ")
	for _, article := range []string{"du ", "de la ", "de l'", "des "} {
		s = strings.TrimPrefix(s, article)
	}
	return capitalize(s)
}

// senatShort are the usual abbreviations of the Sénat's groups, keyed by
// key(name). A group missing here is shown by its full name.
var senatShort = map[string]string{
	"les republicains":                                           "LR",
	"union centriste et independants":                            "UC",
	"union centriste":                                            "UC",
	"socialiste ecologiste et republicain":                       "SER",
	"communiste republicain citoyen et ecologiste kanaky":        "CRCE-K",
	"rassemblement democratique et social europeen":              "RDSE",
	"rassemblement des democrates progressistes et independants": "RDPI",
	"ecologiste solidarite et territoires":                       "GEST",
	"les independants republique et territoires":                 "LIRT",
	"non inscrits": "NI",
}
