// Package render is the markdown pipeline: goldmark with GFM, footnotes,
// auto heading IDs, typographer, chroma syntax highlighting, external-link
// hardening, and custom component tags rendered through templ components.
package render

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/alecthomas/chroma/v2"
)

// Heading is one entry for the table of contents.
type Heading struct {
	Depth int
	ID    string
	Text  string
}

// ComponentTag renders a custom markdown tag (e.g. <diagram src="…"/>) to
// HTML.
type ComponentTag func(attrs map[string]string) templ.Component

type Options struct {
	// CustomTags maps tag names to component renderers. Tags without a
	// hook pass through as raw HTML.
	CustomTags map[string]ComponentTag
}

type Renderer struct {
	md         goldmark.Markdown
	customTags map[string]ComponentTag
}

func New(opts Options) *Renderer {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(
				util.Prioritized(externalLinksTransformer{}, 100),
			),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(), // pass raw HTML (incl. custom tags) through
			renderer.WithNodeRenderers(
				util.Prioritized(&codeBlockRenderer{
					formatter: chromahtml.New(
						chromahtml.WithClasses(true),
						// the wrapper <pre><code> is written manually; chroma
						// emits only the token spans
						chromahtml.PreventSurroundingPre(true),
					),
					style: styles.Get(StyleName),
				}, 100),
			),
		),
	)
	return &Renderer{md: md, customTags: opts.CustomTags}
}

// NewPlain builds a pipeline without highlighting or custom tags, for
// feeds and other sanitized contexts.
func NewPlain() *Renderer {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Footnote, extension.Typographer),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	return &Renderer{md: md}
}

// Markdown renders src to HTML and extracts headings for the table of
// contents.
func (r *Renderer) Markdown(src []byte) (string, []Heading, error) {
	doc := r.md.Parser().Parse(text.NewReader(src))
	headings := collectHeadings(doc, src)
	var buf bytes.Buffer
	if err := r.md.Renderer().Render(&buf, src, doc); err != nil {
		return "", nil, err
	}
	out := r.replaceComponents(buf.String())
	return out, headings, nil
}

// MarkdownTo renders src to a writer, skipping the component pass.
func (r *Renderer) MarkdownTo(w io.Writer, src []byte) error {
	return r.md.Convert(src, w)
}

type codeBlockRenderer struct {
	formatter *chromahtml.Formatter
	style     *chroma.Style
}

func (r *codeBlockRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *codeBlockRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)

	var code strings.Builder
	l := n.Lines().Len()
	for i := 0; i < l; i++ {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}

	lang := string(n.Language(source))
	lexer := lexers.Get(lang)
	if lexer == nil {
		lang = "text"
		lexer = lexers.Fallback
	}
	iterator, err := lexer.Tokenise(nil, code.String())
	if err != nil {
		return ast.WalkStop, err
	}

	// language-* class on <code>, chroma class on <pre> so the generated
	// stylesheet's descendant selectors apply.
	fmt.Fprintf(w, "<pre tabindex=\"0\" class=\"chroma\"><code class=\"language-%s\">", lang)
	if err := r.formatter.Format(w, r.style, iterator); err != nil {
		return ast.WalkStop, err
	}
	w.WriteString("</code></pre>\n")
	return ast.WalkContinue, nil
}

// externalLinksTransformer makes absolute http(s) links open in a new tab
// with rel="noopener noreferrer".
type externalLinksTransformer struct{}

func (externalLinksTransformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
	ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if link, ok := n.(*ast.Link); ok {
			dest := string(link.Destination)
			if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") {
				link.SetAttributeString("target", []byte("_blank"))
				link.SetAttributeString("rel", []byte("noopener noreferrer"))
			}
		}
		return ast.WalkContinue, nil
	})
}

func collectHeadings(doc ast.Node, src []byte) []Heading {
	var out []Heading
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Level < 2 { // TOC starts at h2
			return ast.WalkContinue, nil
		}
		id := headingID(h)
		if id == "" {
			return ast.WalkContinue, nil
		}
		out = append(out, Heading{Depth: h.Level, ID: id, Text: nodeText(h, src)})
		return ast.WalkContinue, nil
	})
	return out
}

func headingID(h *ast.Heading) string {
	for _, attr := range h.Attributes() {
		if string(attr.Name) == "id" {
			if s, ok := attr.Value.([]byte); ok {
				return string(s)
			}
		}
	}
	return ""
}

func nodeText(n ast.Node, src []byte) string {
	var sb strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if t, ok := c.(*ast.Text); ok {
				sb.Write(t.Segment.Value(src))
			}
		}
		return ast.WalkContinue, nil
	})
	return sb.String()
}

// Custom component tags: markdown keeps component-style tags (<diagram
// src alt caption></diagram>, <image-collage srcs alts>…) as raw HTML;
// this pass replaces them with templ-rendered output.

var (
	openTagRe  = regexp.MustCompile(`<([a-z][a-z0-9-]*)((?:\s+[\w-]+="[^"]*")*)\s*(?:/>|>)`)
	closeTagRe = regexp.MustCompile(`</([a-z][a-z0-9-]*)>`)
	attrRe     = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
)

func (r *Renderer) replaceComponents(html string) string {
	if len(r.customTags) == 0 {
		return html
	}
	// Go's RE2 has no backreferences, so drop known closing tags first,
	// then replace the opening tags.
	html = closeTagRe.ReplaceAllStringFunc(html, func(match string) string {
		name := closeTagRe.FindStringSubmatch(match)[1]
		if _, ok := r.customTags[name]; ok {
			return ""
		}
		return match
	})
	return openTagRe.ReplaceAllStringFunc(html, func(match string) string {
		m := openTagRe.FindStringSubmatch(match)
		name, attrStr := m[1], m[2]
		hook, ok := r.customTags[name]
		if !ok {
			return match
		}
		attrs := map[string]string{}
		for _, a := range attrRe.FindAllStringSubmatch(attrStr, -1) {
			attrs[a[1]] = a[2]
		}
		var buf bytes.Buffer
		if err := hook(attrs).Render(context.Background(), &buf); err != nil {
			return fmt.Sprintf("<!-- component %s render error: %v -->", name, err)
		}
		return buf.String()
	})
}
