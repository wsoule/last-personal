package main

import (
	"html/template"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// postTags are the tags a Substack post keeps here, with the attributes each
// may carry. Anything else is unwrapped, so its words stay.
var postTags = map[string][]string{
	"p": nil, "h2": nil, "h3": nil, "h4": nil, "h5": nil, "h6": nil,
	"ul": nil, "ol": {"start"}, "li": nil, "blockquote": nil, "hr": nil, "br": nil,
	"strong": nil, "b": nil, "em": nil, "i": nil, "s": nil, "del": nil, "sup": nil, "sub": nil,
	"code": nil, "pre": nil, "a": {"href"},
	"figure": nil, "figcaption": nil, "img": {"src", "srcset", "width", "height", "alt"},
	"table": nil, "thead": nil, "tbody": nil, "tr": nil, "th": nil, "td": nil,
}

// dropped go with everything inside them: Substack's buttons and sign-up boxes.
var dropped = map[string]bool{
	"script": true, "style": true, "svg": true, "form": true, "button": true, "input": true,
	"iframe": true, "source": true, "noscript": true, "template": true, "math": true,
}

var (
	backticked = regexp.MustCompile("`([^`]+)`")
	notInID    = regexp.MustCompile(`[^a-z0-9]+`)
)

// postBody turns the HTML Substack sends for a post into plain tags the site
// styles itself. It also returns the main headings for the contents list.
func postBody(source string) (template.HTML, []PostHeading) {
	nodes, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return "", nil
	}
	b := bodyBuilder{ids: map[string]int{}}
	// The page's own title is the h1, so a post that uses h1 inside steps down.
	for _, n := range nodes {
		if hasTag(n, "h1") {
			b.step = 1
		}
	}
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range nodes {
		b.add(root, n, false)
	}

	var out strings.Builder
	for n := root.FirstChild; n != nil; n = n.NextSibling {
		if err := html.Render(&out, n); err != nil {
			return "", nil
		}
	}
	return template.HTML(out.String()), b.headings
}

type bodyBuilder struct {
	step     int
	ids      map[string]int
	headings []PostHeading
}

// add copies n under parent, keeping only what postTags allows.
func (b *bodyBuilder) add(parent, n *html.Node, inCode bool) {
	switch n.Type {
	case html.TextNode:
		if inCode {
			parent.AppendChild(textNode(n.Data))
		} else {
			addText(parent, n.Data)
		}
		return
	case html.ElementNode:
	default:
		return
	}

	tag, class := n.Data, attr(n, "class")
	switch {
	case dropped[tag] || strings.Contains(class, "button-wrapper"):
		return
	case strings.Contains(class, "subscription-widget-wrap"):
		// The sign-up box becomes its own line of text, linked to the sign-up.
		if words := strings.TrimSpace(nodeText(n)); words != "" {
			p, a := element("p"), element("a")
			a.Attr = []html.Attribute{{Key: "href", Val: subscribeURL}}
			a.AppendChild(textNode(words))
			p.AppendChild(a)
			parent.AppendChild(p)
		}
		return
	}
	if len(tag) == 2 && tag[0] == 'h' && tag[1] >= '1' && tag[1] <= '6' {
		tag = "h" + string(min(tag[1]+byte(b.step), '6'))
	}
	allowed, keep := postTags[tag]
	if tag == "p" {
		switch strings.TrimSpace(nodeText(n)) {
		case "":
			if !hasTag(n, "img") {
				return // a blank line; the page has its own spacing
			}
		case "---":
			parent.AppendChild(element("hr"))
			return
		}
	}

	to := parent
	if keep {
		to = element(tag)
		for _, key := range allowed {
			if v := attr(n, key); v != "" && safeValue(key, v) {
				to.Attr = append(to.Attr, html.Attribute{Key: key, Val: v})
			}
		}
		switch tag {
		case "img":
			if attr(to, "src") == "" {
				return
			}
			to.Attr = append(to.Attr, html.Attribute{Key: "sizes", Val: "(max-width: 45rem) 100vw, 40rem"}, html.Attribute{Key: "loading", Val: "lazy"})
			if attr(to, "alt") == "" {
				to.Attr = append(to.Attr, html.Attribute{Key: "alt"})
			}
		case "h2", "h3":
			words := strings.TrimSpace(nodeText(n))
			id := b.id(words)
			to.Attr = append(to.Attr, html.Attribute{Key: "id", Val: id})
			b.headings = append(b.headings, PostHeading{ID: id, Text: words, Level: int(tag[1] - '0')})
		}
		parent.AppendChild(to)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.add(to, c, inCode || tag == "code" || tag == "pre")
	}
}

// id makes a heading's anchor, numbered when two headings read the same.
func (b *bodyBuilder) id(words string) string {
	id := strings.Trim(notInID.ReplaceAllString(strings.ToLower(words), "-"), "-")
	if id == "" {
		id = "part"
	}
	b.ids[id]++
	if n := b.ids[id]; n > 1 {
		return id + "-" + string(rune('0'+min(n, 9)))
	}
	return id
}

// addText adds words, setting `anything in backticks` as code.
func addText(parent *html.Node, s string) {
	at := 0
	for _, m := range backticked.FindAllStringSubmatchIndex(s, -1) {
		if m[0] > at {
			parent.AppendChild(textNode(s[at:m[0]]))
		}
		code := element("code")
		code.AppendChild(textNode(s[m[2]:m[3]]))
		parent.AppendChild(code)
		at = m[1]
	}
	if at < len(s) {
		parent.AppendChild(textNode(s[at:]))
	}
}

// safeValue keeps links and pictures on the web: no javascript: or data:.
func safeValue(key, v string) bool {
	switch key {
	case "href":
		u, err := url.Parse(v)
		return err == nil && (u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "mailto")
	case "src":
		return strings.HasPrefix(v, "https://substackcdn.com/")
	case "srcset":
		for _, part := range strings.Split(v, "w, ") {
			if !strings.HasPrefix(strings.TrimSpace(part), "https://substackcdn.com/") {
				return false
			}
		}
	}
	return true
}

func element(tag string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: tag, DataAtom: atom.Lookup([]byte(tag))}
}

func textNode(s string) *html.Node { return &html.Node{Type: html.TextNode, Data: s} }

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasTag(n *html.Node, tag string) bool {
	if n.Type == html.ElementNode && n.Data == tag {
		return true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if hasTag(c, tag) {
			return true
		}
	}
	return false
}

func nodeText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(nodeText(c))
	}
	return b.String()
}
