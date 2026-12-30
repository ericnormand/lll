package web

import (
	"bytes"
	"html/template"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	mdhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// Markdown renders user text with GFM, hard wraps and CSS-class highlighting.
// Raw HTML stays disabled; unknown fences (including mermaid) remain plain.
// Issue keys of the given teams become links; pass only teams the viewer sees.
// Keep renderer types private: Lisette needs HTML, not Chroma's regex types.
func Markdown(source string, teams []string) template.HTML {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
		)),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(issueLinker(teams), 999))),
		goldmark.WithRendererOptions(mdhtml.WithHardWraps()),
	)
	var output bytes.Buffer
	if err := md.Convert([]byte(source), &output); err != nil {
		return template.HTML(template.HTMLEscapeString(source))
	}
	return template.HTML(output.String())
}
