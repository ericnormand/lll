package web

import (
	"html/template"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// issueWord matches a whole word, or words joined by dots as in a file name,
// with the '#', escaped '#', '/' or '=' before it.
var issueWord = regexp.MustCompile(`([/=]|\\#|#)?[\pL\pM\pN_-]+(\.[\pL\pM\pN_-]+)*`)
var issueNumber = regexp.MustCompile(`^[1-9][0-9]*$`)

// issueLabel returns the part of an issueWord match to link, or "" when it is
// not TEAM-NUMBER for one of teams. After a '/' or '=' a key is part of a path
// or an address. It does not check that the issue exists: a link must not reveal it.
func issueLabel(match string, teams []string) string {
	word := strings.TrimLeft(match, `/=\#`)
	dash := strings.LastIndexByte(word, '-')
	if match[0] == '/' || match[0] == '=' || dash < 0 || !issueNumber.MatchString(word[dash+1:]) || !slices.Contains(teams, word[:dash]) {
		return ""
	}
	if match[0] == '#' {
		return match
	}
	return word
}

func issueHref(label string) string { return "/issue/" + strings.TrimPrefix(label, "#") }

// LinkIssues renders plain text, not Markdown, with its issue keys linked.
func LinkIssues(source string, teams []string) template.HTML {
	return template.HTML(issueWord.ReplaceAllStringFunc(template.HTMLEscapeString(source), func(match string) string {
		label := issueLabel(match, teams)
		if label == "" {
			return match
		}
		return strings.TrimSuffix(match, label) + `<a href="` + issueHref(label) + `">` + label + `</a>`
	}))
}

// issueLinker links the issue keys of these teams in parsed Markdown.
type issueLinker []string

func (teams issueLinker) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if n.Kind() == ast.KindCodeSpan || n.Kind() == ast.KindLink {
			return ast.WalkSkipChildren, nil
		}
		if t, ok := n.(*ast.Text); ok && entering {
			// The parser splits text at characters like '_' and ':'.
			for t.NextSibling() != nil && t.Merge(t.NextSibling(), source) {
				t.Parent().RemoveChild(t.Parent(), t.NextSibling())
			}
			teams.link(t, source)
		}
		return ast.WalkContinue, nil
	})
}

// link moves t's keys, and the text before each, to new nodes in front of t.
// t keeps the rest, with its line break.
func (teams issueLinker) link(t *ast.Text, source []byte) {
	base, line := t.Segment.Start, string(source[t.Segment.Start:t.Segment.Stop])
	for _, m := range issueWord.FindAllStringIndex(line, -1) {
		label := issueLabel(line[m[0]:m[1]], teams)
		if label == "" {
			continue
		}
		start, stop := base+m[1]-len(label), base+m[1]
		link := ast.NewLink()
		link.Destination = []byte(issueHref(label))
		link.AppendChild(link, ast.NewTextSegment(text.NewSegment(start, stop)))
		t.Parent().InsertBefore(t.Parent(), t, ast.NewTextSegment(t.Segment.WithStop(start)))
		t.Parent().InsertBefore(t.Parent(), t, link)
		t.Segment = text.NewSegment(stop, t.Segment.Stop)
	}
}
