// Package assets embeds the static tree (fonts, icons, images, generated
// CSS) so the production binary is self-contained.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
)

//go:embed all:static
var staticFS embed.FS

func Static() fs.FS {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // impossible: the directory is embedded
	}
	return sub
}

// SiteCSSVersion is a short content hash of the embedded css/site.css,
// used as the ?v= cache-buster on the stylesheet link so a cached
// stylesheet never goes stale across deploys.
var SiteCSSVersion = func() string {
	b, err := fs.ReadFile(staticFS, "static/css/site.css")
	if err != nil {
		return "0"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}()
