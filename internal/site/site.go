// Package site wires the render pipeline to the UI: it builds the
// renderer with custom component tags and loads content stores with it.
package site

import (
	"io/fs"
	"strings"

	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/render"
	"go.stevedylan.dev/ui/components"
)

// NewRenderer builds the markdown renderer with the custom component
// tags wired to templ components.
func NewRenderer() *render.Renderer {
	return render.New(render.Options{
		CustomTags: map[string]render.ComponentTag{
			"diagram": func(attrs map[string]string) components.Component {
				return components.Diagram(attrs["src"], attrs["alt"], attrs["caption"])
			},
			"image-collage": func(attrs map[string]string) components.Component {
				return components.ImageCollage(
					splitList(attrs["srcs"]),
					splitList(attrs["alts"]),
				)
			},
		},
	})
}

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "|")
}

// LoadStore loads the content collection from fsys using the wired
// renderer.
func LoadStore(fsys fs.FS) (*content.Store, error) {
	return content.Load(fsys, NewRenderer())
}
