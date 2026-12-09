package parlement

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The Assemblée nationale's open data: every public vote of the
// legislature, one JSON file each, and its political bodies (for the
// groups' names). Both are rebuilt every night.
const (
	legislature  = "17"
	scrutinsURL  = "https://data.assemblee-nationale.fr/static/openData/repository/" + legislature + "/loi/scrutins/Scrutins.json.zip"
	organesURL   = "https://data.assemblee-nationale.fr/static/openData/repository/" + legislature + "/amo/deputes_actifs_mandats_actifs_organes/AMO10_deputes_actifs_mandats_actifs_organes.json.zip"
	anVoteURL    = "https://www.assemblee-nationale.fr/dyn/" + legislature + "/scrutins/"
	maxZipLength = 200 << 20
)

// assembleeSource keeps what was last read, so that an unchanged file is
// not downloaded again (If-Modified-Since).
type assembleeSource struct {
	mu       sync.Mutex
	modified string
	votes    []Vote
	groups   map[string]groupName
	since    time.Time
}

var assemblee = &assembleeSource{}

type groupName struct{ name, short string }

func (s *assembleeSource) load(since time.Time) ([]Vote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if s.groups == nil {
		body, _, err := get(ctx, organesURL, maxZipLength, "")
		if err != nil {
			return nil, err
		}
		if s.groups, err = parseGroups(body); err != nil {
			return nil, err
		}
	}

	modified := s.modified
	if !s.since.Equal(since) {
		modified = "" // other period: read it all again
	}
	body, lastModified, err := get(ctx, scrutinsURL, maxZipLength, modified)
	if err != nil {
		return s.votes, err
	}
	if body == nil {
		return s.votes, nil // not modified
	}
	votes, err := parseScrutins(body, s.groups, since)
	if err != nil {
		return s.votes, err
	}
	s.votes, s.modified, s.since = votes, lastModified, since
	return votes, nil
}

// parseGroups reads the political groups (organes of type GP) of the
// AMO archive.
func parseGroups(archive []byte) (map[string]groupName, error) {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	out := map[string]groupName{}
	for _, f := range z.File {
		if !strings.Contains(f.Name, "/organe/") {
			continue
		}
		data, err := readZipFile(f)
		if err != nil {
			return nil, err
		}
		var o struct {
			Organe struct {
				UID          string `json:"uid"`
				CodeType     string `json:"codeType"`
				Libelle      string `json:"libelle"`
				LibelleAbrev string `json:"libelleAbrev"`
			} `json:"organe"`
		}
		if json.Unmarshal(data, &o) != nil || o.Organe.CodeType != "GP" {
			continue
		}
		out[o.Organe.UID] = groupName{o.Organe.Libelle, o.Organe.LibelleAbrev}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("aucun groupe politique dans l'archive des organes")
	}
	return out, nil
}

func readZipFile(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 16<<20))
}

// count is a number the open data writes as a string.
type count int

func (c *count) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*c = 0
		return nil
	}
	n, err := strconv.Atoi(s)
	*c = count(n)
	return err
}

// oneOrMany is a list the open data writes as a lone object when it has
// one element.
type oneOrMany[T any] []T

func (l *oneOrMany[T]) UnmarshalJSON(b []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte("[")) {
		return json.Unmarshal(b, (*[]T)(l))
	}
	if string(bytes.TrimSpace(b)) == "null" {
		return nil
	}
	var one T
	if err := json.Unmarshal(b, &one); err != nil {
		return err
	}
	*l = []T{one}
	return nil
}

type decompte struct {
	NonVotants count `json:"nonVotants"`
	Pour       count `json:"pour"`
	Contre     count `json:"contre"`
	Abstention count `json:"abstentions"`
}

type scrutinFile struct {
	Scrutin struct {
		Numero      count  `json:"numero"`
		DateScrutin string `json:"dateScrutin"`
		Titre       string `json:"titre"`
		Sort        struct {
			Code string `json:"code"`
		} `json:"sort"`
		SyntheseVote struct {
			NombreVotants count    `json:"nombreVotants"`
			Decompte      decompte `json:"decompte"`
		} `json:"syntheseVote"`
		VentilationVotes struct {
			Organe struct {
				Groupes struct {
					Groupe oneOrMany[struct {
						OrganeRef           string `json:"organeRef"`
						NombreMembresGroupe count  `json:"nombreMembresGroupe"`
						Vote                struct {
							PositionMajoritaire string   `json:"positionMajoritaire"`
							DecompteVoix        decompte `json:"decompteVoix"`
						} `json:"vote"`
					}] `json:"groupe"`
				} `json:"groupes"`
			} `json:"organe"`
		} `json:"ventilationVotes"`
	} `json:"scrutin"`
}

// parseScrutins reads, from the archive of every vote, those on a whole
// bill held since since.
func parseScrutins(archive []byte, groups map[string]groupName, since time.Time) ([]Vote, error) {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	sinceDay := since.Format("2006-01-02")
	var out []Vote
	for _, f := range z.File {
		data, err := readZipFile(f)
		if err != nil {
			return nil, err
		}
		// Most votes are on amendments: skip them before decoding.
		if !bytes.Contains(data, []byte(`"titre": "l'ensemble`)) && !bytes.Contains(data, []byte(`"titre":"l'ensemble`)) {
			continue
		}
		var sf scrutinFile
		if err := json.Unmarshal(data, &sf); err != nil {
			return nil, fmt.Errorf("%s : %w", f.Name, err)
		}
		if v, ok := assembleeVote(sf, groups); ok && v.Date >= sinceDay {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

func assembleeVote(sf scrutinFile, groups map[string]groupName) (Vote, bool) {
	s := sf.Scrutin
	bill, stage, ok := parseTitle(s.Titre)
	if !ok {
		return Vote{}, false
	}
	d := s.SyntheseVote.Decompte
	v := Vote{
		Chamber:    Assemblee,
		Number:     int(s.Numero),
		Date:       s.DateScrutin,
		Stage:      stage,
		Adopted:    strings.HasPrefix(s.Sort.Code, "adopt"),
		Voters:     int(s.SyntheseVote.NombreVotants),
		For:        int(d.Pour),
		Against:    int(d.Contre),
		Abstention: int(d.Abstention),
		NonVoting:  int(d.NonVotants),
		URL:        anVoteURL + strconv.Itoa(int(s.Numero)),
		bill:       bill,
	}
	for _, g := range s.VentilationVotes.Organe.Groupes.Groupe {
		name := groups[g.OrganeRef]
		if name.name == "" {
			name = groupName{"Autre groupe", ""}
		}
		c := g.Vote.DecompteVoix
		pos := g.Vote.PositionMajoritaire
		switch pos {
		case For, Against:
		case "abstention", "abstentions":
			pos = Abstain
		default:
			pos = position(int(c.Pour), int(c.Contre), int(c.Abstention))
		}
		v.Groups = append(v.Groups, GroupVote{
			Name:       name.name,
			Short:      name.short,
			Members:    int(g.NombreMembresGroupe),
			For:        int(c.Pour),
			Against:    int(c.Contre),
			Abstention: int(c.Abstention),
			NonVoting:  int(c.NonVotants),
			Position:   pos,
		})
	}
	sortGroups(v.Groups)
	return v, true
}

// sortGroups puts the largest groups first.
func sortGroups(g []GroupVote) {
	sort.SliceStable(g, func(i, j int) bool { return g[i].Members > g[j].Members })
}
