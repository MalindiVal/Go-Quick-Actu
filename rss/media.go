package rss

import (
	"strings"

	ext "github.com/mmcdole/gofeed/extensions"
)

// mediaDescription returns the Media RSS description of an item, at the
// top level or inside media:group, or "".
func mediaDescription(exts ext.Extensions) string {
	media := exts["media"]
	if media == nil {
		return ""
	}
	for _, d := range media["description"] {
		if strings.TrimSpace(d.Value) != "" {
			return d.Value
		}
	}
	for _, g := range media["group"] {
		for _, d := range g.Children["description"] {
			if strings.TrimSpace(d.Value) != "" {
				return d.Value
			}
		}
	}
	return ""
}
