package logos

import (
	"reflect"
	"testing"
)

func TestCandidates(t *testing.T) {
	page := `<html><head>
<link rel="icon" href="/favicon-16.png" sizes="16x16">
<link rel="icon" type="image/svg+xml" href="/logo.svg">
<link rel="shortcut icon" href="/favicon-32.png" sizes="32x32">
<link rel="apple-touch-icon" href="https://cdn.example.fr/touch.png">
<link rel="stylesheet" href="/style.css">
<meta property="og:image" content="https://yt3.example.com/avatar=s900-c-k-no">
</head></html>`

	got := Candidates(page, "https://www.example.fr/", false)
	want := []string{
		"https://cdn.example.fr/touch.png",
		"https://www.example.fr/favicon-32.png",
		"https://www.example.fr/favicon-16.png",
		"https://www.example.fr/favicon.ico",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("site :\n got %v\nwant %v", got, want)
	}

	// Chaîne YouTube : l'avatar (image de partage) passe devant le logo de YouTube.
	got = Candidates(page, "https://www.youtube.com/channel/UC123", true)
	if got[0] != "https://yt3.example.com/avatar=s176-c-k-no" {
		t.Fatalf("YouTube : %v", got)
	}
}

func TestCandidatesUnquotedAndUnsafe(t *testing.T) {
	page := `<link rel=icon href=/f.png><link rel="icon" href="javascript:alert(1)">`
	got := Candidates(page, "https://site.fr/a/", false)
	want := []string{"https://site.fr/f.png", "https://site.fr/favicon.ico"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestImageType(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000")
	ico := []byte{0, 0, 1, 0, 1, 0, 16, 16}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	html := []byte("<!DOCTYPE html><html></html>")
	for _, c := range []struct {
		data []byte
		want string
	}{{png, "image/png"}, {ico, "image/x-icon"}, {svg, ""}, {html, ""}} {
		if got := imageType(c.data); got != c.want {
			t.Errorf("imageType(%q) = %q, want %q", c.data[:4], got, c.want)
		}
	}
}
