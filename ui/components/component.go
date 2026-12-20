package components

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/a-h/templ"
)

// Component is what all components in this package return: an alias of
// templ.Component so callers (e.g. the render hooks) don't need to know.
type Component = templ.Component

type PaginationLink struct {
	URL     string
	Text    string
	SRLabel string
}

// diagramID derives a stable element id from the image src.
func diagramID(src string) string {
	sum := sha256.Sum256([]byte(src))
	return "dg" + hex.EncodeToString(sum[:4])
}

func altAt(alts []string, i int) string {
	if i < len(alts) {
		return alts[i]
	}
	return ""
}

func indexAttr(i int) string {
	return fmt.Sprintf("%d", i)
}

func fmtInt(n int) string { return strconv.Itoa(n) }

func parseURL(raw string) (*url.URL, error) { return url.Parse(raw) }

func parseAnyTime(s string) (time.Time, error) {
	layouts := []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised time %q", s)
}
