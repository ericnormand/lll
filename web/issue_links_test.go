package web

import (
	"strings"
	"testing"
)

func TestIssueLinks(t *testing.T) {
	link := func(label string) string {
		return `<a href="/issue/` + strings.TrimPrefix(label, "#") + `">` + label + `</a>`
	}
	key := link("ENG-12")
	for _, tc := range []struct{ name, source, want string }{
		{"key", "see ENG-12 now", "<p>see " + key + " now</p>"},
		{"hash stays in the label", "see #ENG-12", "<p>see " + link("#ENG-12") + "</p>"},
		{"hash at line start is no heading", "#ENG-12 is done", "<p>" + link("#ENG-12") + " is done</p>"},
		{"escaped hash", `\#ENG-12`, "<p>#" + key + "</p>"},
		{"punctuation", "(ENG-12), ENG-12.", "<p>(" + key + "), " + key + ".</p>"},
		{"emphasis", "_ENG-12_ **ENG-12**", "<p><em>" + key + "</em> <strong>" + key + "</strong></p>"},
		{"line breaks", "ENG-12\nENG-12", "<p>" + key + "<br>\n" + key + "</p>"},
		{"heading", "# ENG-12", "<h1>" + key + "</h1>"},
		{"team key with a dash and digit", "WEB-2-7", "<p>" + link("WEB-2-7") + "</p>"},
		{"unknown team", "UTF-8 GPT-4 OPS-1", "<p>UTF-8 GPT-4 OPS-1</p>"},
		{"exact case", "eng-12 Eng-12", "<p>eng-12 Eng-12</p>"},
		{"longer word", "XENG-12 ENG-12a ENG-12-x a_ENG-12 éENG-12", "<p>XENG-12 ENG-12a ENG-12-x a_ENG-12 éENG-12</p>"},
		{"file name", "ENG-12.png a.ENG-12", "<p>ENG-12.png a.ENG-12</p>"},
		{"not a number", "ENG-0 ENG-", "<p>ENG-0 ENG-</p>"},
		{"code span", "`ENG-12`", "<p><code>ENG-12</code></p>"},
		{"code block", "    ENG-12", "<pre><code>ENG-12\n</code></pre>"},
		{"link", "[ENG-12](/x)", `<p><a href="/x">ENG-12</a></p>`},
		{"image", "![ENG-12](/x)", `<p><img src="/x" alt="ENG-12"></p>`},
		{"autolinked address", "https://a.test/ENG-12", `<p><a href="https://a.test/ENG-12">https://a.test/ENG-12</a></p>`},
		{"address goldmark leaves as text", "http://localhost:81/a_b/ENG-12?key=ENG-12", "<p>http://localhost:81/a_b/ENG-12?key=ENG-12</p>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.TrimSpace(string(Markdown(tc.source, []string{"ENG", "WEB-2"})))
			if got != tc.want {
				t.Errorf("Markdown(%q)\n got %s\nwant %s", tc.source, got, tc.want)
			}
		})
	}
	if got := string(Markdown("ENG-12", nil)); strings.Contains(got, "<a") {
		t.Errorf("a viewer who sees no team got a link: %s", got)
	}
	got := string(LinkIssues("<b> #ENG-12 & /ENG-12 https://a.test/?key=ENG-12 ENG-12.png *x*", []string{"ENG"}))
	if want := "&lt;b&gt; " + link("#ENG-12") + " &amp; /ENG-12 https://a.test/?key=ENG-12 ENG-12.png *x*"; got != want {
		t.Errorf("LinkIssues\n got %s\nwant %s", got, want)
	}
}
