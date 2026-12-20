package render

import (
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
)

// StyleName is the chroma style for code blocks: a port of the Darkmatter
// VS Code theme.
const StyleName = "darkmatter"

func init() {
	styles.Register(chroma.MustNewStyle(StyleName, chroma.StyleEntries{
		chroma.Background:        "#999999 bg:#121113",
		chroma.Text:              "#999999",
		chroma.Error:             "#ffffff",
		chroma.Comment:           "#444444 italic",
		chroma.Keyword:           "#999999",
		chroma.KeywordType:       "#e78a52",
		chroma.Operator:          "#c1c1c1",
		chroma.OperatorWord:      "#999999",
		chroma.Punctuation:       "#999999",
		chroma.Name:              "#999999",
		chroma.NameAttribute:     "#c1c1c1",
		chroma.NameClass:         "#e78a52",
		chroma.NameConstant:      "#e78a52",
		chroma.NameDecorator:     "#aaabab",
		chroma.NameFunction:      "#aaabab",
		chroma.NameNamespace:     "#e78a52",
		chroma.NameTag:           "#5f8787",
		chroma.NameVariable:      "#5f8787",
		chroma.NameBuiltin:       "#c1c1c1",
		chroma.Literal:           "#c1c1c1",
		chroma.LiteralNumber:     "#c1c1c1",
		chroma.String:            "#fbcb96",
		chroma.GenericHeading:    "#5f8787",
		chroma.GenericSubheading: "#5f8787",
		chroma.GenericDeleted:    "#5f8787",
		chroma.GenericInserted:   "#fbcb96",
		chroma.GenericEmph:       "italic",
		chroma.GenericStrong:     "bold",
	}))
}

// WriteChromaCSS writes the class-based stylesheet for the darkmatter
// style (served at /css/chroma.css and written to dist/ at build time).
func WriteChromaCSS(w io.Writer) error {
	formatter := html.New(html.WithClasses(true))
	return formatter.WriteCSS(w, styles.Get(StyleName))
}
