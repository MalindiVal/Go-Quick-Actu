// Package logos finds and keeps the logo of each source, read from its
// site: the icon the site declares for home screens (apple-touch-icon),
// else its largest declared icon, else /favicon.ico. A YouTube channel's
// logo is its avatar, which its page gives as its share image.
//
// Logos are kept in memory: a few kilobytes per source, read again after
// a week. A site without a usable logo is asked again after an hour, one
// that did not answer (network error, timeout) after a minute.
package logos

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Logo is an image ready to be served.
type Logo struct {
	Data        []byte
	ContentType string
}

// ErrNotFound means the site declares no usable logo, or refuses it. Any
// other error is temporary: the site did not answer.
var ErrNotFound = errors.New("aucun logo trouvé")

const (
	userAgent = "Mozilla/5.0 (compatible; GoQuickActu/1.0; +https://github.com/MalindiVal/Go-Quick-Actu)"
	// A page is read up to its </head>, where icons are declared; but a
	// YouTube channel page declares its avatar after 900 KB of scripts.
	pageLimit = 2 << 20
	// A logo bigger than this is not a logo.
	imageLimit = 512 << 10
	keepFound  = 7 * 24 * time.Hour
	keepMissed = time.Hour
	keepFailed = time.Minute
)

var client = &http.Client{Timeout: 10 * time.Second}

type entry struct {
	ready   chan struct{}
	logo    *Logo
	err     error
	expires time.Time
}

var cache = struct {
	sync.Mutex
	entries map[string]*entry
}{entries: map[string]*entry{}}

// At most this many sites are read at once, when a page shows many logos.
var slots = make(chan struct{}, 10)

// Get returns the logo of the site (home page or YouTube channel page),
// from the cache or read from the site. Concurrent calls for the same
// site share one read.
func Get(ctx context.Context, site string) (*Logo, error) {
	cache.Lock()
	e := cache.entries[site]
	if e != nil {
		select {
		case <-e.ready:
			if time.Now().After(e.expires) {
				e = nil
			}
		default: // being read
		}
	}
	if e == nil {
		e = &entry{ready: make(chan struct{})}
		cache.entries[site] = e
		cache.Unlock()
		go fill(e, site)
	} else {
		cache.Unlock()
	}

	select {
	case <-e.ready:
		return e.logo, e.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Warm reads the logos of the given sites in the background, so that the
// first page showing them does not wait for 75 sites at once (about 30
// seconds). It returns at once; it logs how many were found.
func Warm(sites []string) {
	go func() {
		start := time.Now()
		var wg sync.WaitGroup
		var mu sync.Mutex
		found, unique := 0, map[string]bool{}
		for _, site := range sites {
			if unique[site] {
				continue
			}
			unique[site] = true
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := Get(context.Background(), site); err == nil {
					mu.Lock()
					found++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		log.Printf("logos : %d sites sur %d ont un logo (%s)", found, len(unique), time.Since(start).Round(time.Second))
	}()
}

// fill reads the logo without the caller's context: a reader leaving the
// page does not waste the read, the next one gets it.
func fill(e *entry, site string) {
	slots <- struct{}{}
	defer func() { <-slots }()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	e.logo, e.err = find(ctx, site)
	if e.err != nil && !errors.Is(e.err, ErrNotFound) && ctx.Err() == nil {
		// A site that did not answer often does a moment later.
		time.Sleep(time.Second)
		e.logo, e.err = find(ctx, site)
	}
	switch {
	case e.err == nil:
		e.expires = time.Now().Add(keepFound)
	case errors.Is(e.err, ErrNotFound):
		e.expires = time.Now().Add(keepMissed)
	default:
		e.expires = time.Now().Add(keepFailed)
	}
	close(e.ready)
}

func find(ctx context.Context, site string) (*Logo, error) {
	var candidates []string
	until := headEnd
	if isYouTube(site) {
		until = shareImageTag
	}
	page, base, err := fetchPage(ctx, site, until)
	switch {
	case isYouTube(site):
		// A channel's logo is its avatar; YouTube's own icons are not.
		if err != nil {
			return nil, refused(err)
		}
		if c := Candidates(string(page), base, true); len(c) > 0 && !isYouTube(c[0]) {
			candidates = c[:1]
		}
	case err == nil:
		candidates = Candidates(string(page), base, false)
	case errors.As(err, new(statusError)):
		// The page is refused (often to robots): the icons at their
		// conventional addresses may still be served.
		candidates = []string{absolute("/apple-touch-icon.png", site), absolute("/favicon.ico", site)}
	default:
		return nil, err
	}
	var failed error
	for _, candidate := range candidates {
		data, err := fetchImage(ctx, candidate)
		if err != nil {
			if !errors.As(err, new(statusError)) && failed == nil {
				failed = err
			}
			continue
		}
		if ct := imageType(data); ct != "" {
			return &Logo{Data: data, ContentType: ct}, nil
		}
	}
	// An icon that did not answer may be the logo: try again later.
	if failed != nil {
		return nil, failed
	}
	return nil, ErrNotFound
}

var (
	headEnd       = regexp.MustCompile(`(?i)</head>`)
	shareImageTag = regexp.MustCompile(`(?i)property=["']og:image["'][^>]*>`)
)

// statusError is an HTTP answer other than 200: the site answered, and
// will most likely answer the same next time.
type statusError struct{ status string }

func (e statusError) Error() string { return e.status }

// refused turns a refusal of the site into ErrNotFound; a network error
// stays temporary.
func refused(err error) error {
	if errors.As(err, new(statusError)) {
		return fmt.Errorf("%w (%v)", ErrNotFound, err)
	}
	return err
}

func isYouTube(site string) bool {
	u, err := url.Parse(site)
	return err == nil && strings.TrimPrefix(u.Host, "www.") == "youtube.com"
}

// get sends a GET request and returns the response if it is a 200.
func get(ctx context.Context, link, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, statusError{res.Status}
	}
	return res, nil
}

// fetchPage reads a page until the until pattern appears (or pageLimit
// bytes): no need to download a whole home page for its icons. base is
// the final URL, after redirects, against which its links resolve.
func fetchPage(ctx context.Context, link string, until *regexp.Regexp) (page []byte, base string, err error) {
	res, err := get(ctx, link, "text/html")
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	chunk := make([]byte, 32<<10)
	for len(page) < pageLimit {
		n, err := res.Body.Read(chunk)
		page = append(page, chunk[:n]...)
		// Look again only in the new bytes, plus a margin for a tag cut in two.
		from := max(0, len(page)-n-512)
		if until.Match(page[from:]) || err != nil {
			if err != nil && err != io.EOF && len(page) == 0 {
				return nil, "", err
			}
			break
		}
	}
	return page, res.Request.URL.String(), nil
}

// fetchImage reads an image of at most imageLimit bytes.
func fetchImage(ctx context.Context, link string) ([]byte, error) {
	res, err := get(ctx, link, "image/*")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	// One byte more than allowed tells a too big image from a full one.
	data, err := io.ReadAll(io.LimitReader(res.Body, imageLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > imageLimit {
		return nil, statusError{"image trop lourde"}
	}
	return data, nil
}

// imageType returns the type of a raster image, or "". SVG is refused: an
// SVG served from the site's own address could run scripts if opened
// directly.
func imageType(data []byte) string {
	ct := http.DetectContentType(data)
	switch ct {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp", "image/x-icon", "image/vnd.microsoft.icon":
		return ct
	}
	// DetectContentType does not know every .ico header variant.
	if len(data) > 4 && data[0] == 0 && data[1] == 0 && data[2] == 1 && data[3] == 0 {
		return "image/x-icon"
	}
	return ""
}

var (
	tagRe  = regexp.MustCompile(`(?is)<(link|meta)\s[^>]*>`)
	attrRe = regexp.MustCompile(`(?is)([a-z:_-]+)\s*=\s*("([^"]*)"|'([^']*)'|([^\s"'>]+))`)
	sizeRe = regexp.MustCompile(`(\d+)x(\d+)`)
	// A YouTube avatar URL ends with its size ("=s900-c-k-..."): 176 px
	// is plenty for a logo and much lighter.
	avatarSize = regexp.MustCompile(`=s\d+-`)
)

type icon struct {
	url   string
	rank  int // apple-touch-icon first, then other icons
	size  int // largest declared side, 0 if unknown
	order int
}

// Candidates lists, best first, the images of a page that may be its
// logo: the share image first for a YouTube channel (its avatar), then
// apple-touch-icons, then icons by declared size, then /favicon.ico.
func Candidates(page, base string, video bool) []string {
	var icons []icon
	var share string
	for i, tag := range tagRe.FindAllString(page, -1) {
		attrs := map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = html.UnescapeString(m[3] + m[4] + m[5])
		}
		if strings.HasPrefix(strings.ToLower(tag), "<meta") {
			if p := strings.ToLower(attrs["property"]); (p == "og:image" || p == "og:image:url") && share == "" {
				share = absolute(attrs["content"], base)
			}
			continue
		}
		rel := " " + strings.ToLower(attrs["rel"]) + " "
		u := absolute(attrs["href"], base)
		if u == "" || strings.Contains(strings.ToLower(attrs["type"]), "svg") || strings.HasSuffix(strings.ToLower(strings.SplitN(u, "?", 2)[0]), ".svg") {
			continue
		}
		ic := icon{url: u, order: i, size: declaredSize(attrs["sizes"])}
		switch {
		case strings.Contains(rel, " apple-touch-icon ") || strings.Contains(rel, " apple-touch-icon-precomposed "):
			ic.rank = 0
		case strings.Contains(rel, " icon "):
			ic.rank = 1
		default:
			continue
		}
		icons = append(icons, ic)
	}
	sort.SliceStable(icons, func(a, b int) bool {
		if icons[a].rank != icons[b].rank {
			return icons[a].rank < icons[b].rank
		}
		return icons[a].size > icons[b].size
	})

	var out []string
	seen := map[string]bool{}
	add := func(u string) {
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	if video {
		add(avatarSize.ReplaceAllString(share, "=s176-"))
	}
	for _, ic := range icons {
		add(ic.url)
	}
	add(absolute("/favicon.ico", base))
	return out
}

func declaredSize(sizes string) int {
	best := 0
	for _, m := range sizeRe.FindAllStringSubmatch(sizes, -1) {
		if n, _ := strconv.Atoi(m[1]); n > best {
			best = n
		}
	}
	return best
}

// absolute resolves ref against base and keeps only http(s) URLs.
func absolute(ref, base string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if b, err := url.Parse(base); err == nil {
		u = b.ResolveReference(u)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.String()
}
