// Package sources is the single source of truth for the RSS/Atom feeds the
// application aggregates. It is imported both by the controllers (to fetch
// feeds and expose them over the API) and by the db package (to seed the
// "sources" table), so the two never drift apart.
//
// The list comes from a JSON file: sources.json, embedded in the binary,
// or the file named by SOURCES_FILE, which replaces it without a rebuild.
// An invalid file stops the application at startup with the reason.
package sources

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"goquickactu/topics"
)

// Kind tells what sort of outlet a source is, because a press article, an
// official communiqué and a social media post are not read the same way.
type Kind string

const (
	// KindMedia is a news outlet with an editorial team.
	KindMedia Kind = "media"
	// KindOfficial is an institution speaking for itself (parliament,
	// ministry, statistics office...): primary source, but its own framing.
	KindOfficial Kind = "official"
	// KindSocial is user-generated content from a social network: close to
	// public opinion, but unverified.
	KindSocial Kind = "social"
	// KindParty is a political party's own statements: first-hand position
	// of the party, partisan by nature.
	KindParty Kind = "party"
	// KindNGO is an association or NGO (human rights, environment,
	// humanitarian aid...): first-hand field knowledge and reports, but it
	// defends a cause.
	KindNGO Kind = "ngo"
)

// Source describes one RSS/Atom feed used for aggregation, its kind, and
// a commonly cited characterization of its editorial/political leaning.
//
// These labels are indicative simplifications of a much more nuanced
// reality (ownership, editorial line, and journalists' own views can all
// diverge), drawn from widely shared media-literacy characterizations of
// the French press landscape. They are provided for transparency so
// readers can factor source leaning into how they read an article, not as
// an authoritative judgment.
type Source struct {
	Name string `json:"name"`
	// URL is the feed: read from the file, never sent by the API.
	URL string `json:"-"`
	// Site is the outlet's home page (or its YouTube channel page): where
	// its logo is looked for, and where a reader can visit it.
	Site             string `json:"site"`
	Kind             Kind   `json:"type"`
	PoliticalLeaning string `json:"political_leaning"`
	// Specialty is the news type (one of topics.Topics) a specialized
	// outlet covers; empty for general-interest sources.
	Specialty string `json:"specialty,omitempty"`
	// Investigative marks outlets whose work is mainly investigative
	// journalism: fewer articles, but revelations the rest of the press
	// often picks up afterwards.
	Investigative bool `json:"investigative,omitempty"`
	// Video marks a YouTube channel: its items are videos, shown with a
	// player rather than as text articles.
	Video bool `json:"video,omitempty"`
	// FactCheck marks a fact-checking desk or outlet: its articles check
	// claims (true, false, misleading...) rather than report news.
	FactCheck bool `json:"factcheck,omitempty"`
}

// VideoSources returns the names of the YouTube channels.
func VideoSources() []string { return names(func(s Source) bool { return s.Video }) }

// FactCheckSources returns the names of the fact-checking sources.
func FactCheckSources() []string { return names(func(s Source) bool { return s.FactCheck }) }

func names(keep func(Source) bool) []string {
	var out []string
	for _, s := range FeedSources {
		if keep(s) {
			out = append(out, s.Name)
		}
	}
	return out
}

// FeedSources is the list of sources, loaded once at startup.
var FeedSources = mustLoad()

//go:embed sources.json
var embedded []byte

// fileSource is one entry of the JSON file. Unlike Source, it carries the
// feed URL.
type fileSource struct {
	Name             string `json:"name"`
	Type             Kind   `json:"type"`
	URL              string `json:"url"`
	Site             string `json:"site,omitempty"`
	PoliticalLeaning string `json:"political_leaning"`
	Specialty        string `json:"specialty,omitempty"`
	Investigative    bool   `json:"investigative,omitempty"`
	Video            bool   `json:"video,omitempty"`
	FactCheck        bool   `json:"factcheck,omitempty"`
}

func mustLoad() []Source {
	data, origin := embedded, "sources.json (intégré)"
	if path := strings.TrimSpace(os.Getenv("SOURCES_FILE")); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("sources : lecture de SOURCES_FILE : %v", err)
		}
		data, origin = b, path
	}
	list, err := Parse(data)
	if err != nil {
		log.Fatalf("sources : %s : %v", origin, err)
	}
	return list
}

// Parse reads and checks a sources file: {"sources": [...]}. Unknown
// fields are refused, so that a misspelled field is not silently ignored.
func Parse(data []byte) ([]Source, error) {
	var file struct {
		Sources []fileSource `json:"sources"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("JSON invalide : %w", err)
	}
	if len(file.Sources) == 0 {
		return nil, fmt.Errorf("aucune source")
	}

	names, urls := map[string]bool{}, map[string]bool{}
	out := make([]Source, 0, len(file.Sources))
	for i, f := range file.Sources {
		s := Source{
			Name:             strings.TrimSpace(f.Name),
			URL:              strings.TrimSpace(f.URL),
			Site:             strings.TrimSpace(f.Site),
			Kind:             f.Type,
			PoliticalLeaning: strings.TrimSpace(f.PoliticalLeaning),
			Specialty:        strings.TrimSpace(f.Specialty),
			Investigative:    f.Investigative,
			Video:            f.Video,
			FactCheck:        f.FactCheck,
		}
		if s.Site == "" {
			s.Site = DefaultSite(s.URL)
		}
		if err := check(s, names, urls); err != nil {
			label := s.Name
			if label == "" {
				label = fmt.Sprintf("n° %d", i+1)
			}
			return nil, fmt.Errorf("source %s : %w", label, err)
		}
		names[s.Name], urls[s.URL] = true, true
		out = append(out, s)
	}
	return out, nil
}

func check(s Source, names, urls map[string]bool) error {
	switch {
	case s.Name == "":
		return fmt.Errorf("nom manquant")
	case names[s.Name]:
		return fmt.Errorf("nom en double")
	case s.URL == "":
		return fmt.Errorf("url manquante")
	case urls[s.URL]:
		return fmt.Errorf("flux en double : %s", s.URL)
	}
	if u, err := url.Parse(s.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("url invalide : %q", s.URL)
	}
	if u, err := url.Parse(s.Site); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("site invalide : %q", s.Site)
	}
	switch s.Kind {
	case KindMedia, KindOfficial, KindSocial, KindParty, KindNGO:
	default:
		return fmt.Errorf("type %q inconnu (media, official, social, party ou ngo)", s.Kind)
	}
	if s.Kind != KindMedia && (s.Specialty != "" || s.Investigative || s.Video || s.FactCheck) {
		return fmt.Errorf("specialty, investigative, video et factcheck sont réservés au type media")
	}
	if s.Specialty != "" && !topics.IsValid(s.Specialty) {
		return fmt.Errorf("spécialité %q absente des types d'actualité", s.Specialty)
	}
	return nil
}

// DefaultSite derives a source's home page from its feed when the file
// gives none: the channel page for a YouTube feed, else the feed's
// scheme and host. A feed served from a separate host (feeds.example.fr,
// api.example.fr) needs an explicit "site" in the file.
func DefaultSite(feed string) string {
	u, err := url.Parse(feed)
	if err != nil || u.Host == "" {
		return ""
	}
	if strings.TrimPrefix(u.Host, "www.") == "youtube.com" {
		if id := u.Query().Get("channel_id"); id != "" {
			return "https://www.youtube.com/channel/" + id
		}
	}
	return u.Scheme + "://" + u.Host + "/"
}
