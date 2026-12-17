package trending

import (
	"strings"
)

// Key is the form keywords are compared under: lower case, single spaces.
func Key(keyword string) string {
	return strings.ToLower(strings.Join(strings.Fields(keyword), " "))
}
