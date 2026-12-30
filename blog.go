package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// blogDir holds one Markdown file per post. blogs/README.md says how to add one.
const blogDir = "blogs"

// summaryLimit caps the summary shown on the blog list, in bytes.
const summaryLimit = 220

// Post is one Markdown file from blogDir.
type Post struct {
	Title    string
	Slug     string // the post's address: /blog/<slug>
	Date     time.Time
	Summary  string
	Headings []PostHeading
	Content  template.HTML
	Original string // where it was first published, when that's Substack
}

// PostHeading is one entry in a post's contents list.
type PostHeading struct {
	ID    string
	Text  string
	Level int
}

// PublishedOn renders the post's date, or "" when the filename has none.
func (p Post) PublishedOn() string {
	if p.Date.IsZero() {
		return ""
	}
	return p.Date.Format("Jan 02, 2006")
}

// BlogsPageData represents the data passed to the blog list page
type BlogsPageData struct {
	BasePageData
	Posts        []Post
	SubscribeURL string
}

// BlogPageData represents the data passed to individual blog pages
type BlogPageData struct {
	BasePageData
	Post
	Prev, Next   *Post // newer and older
	SubscribeURL string
}

var (
	markdown = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	datedFilename = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(.+)$`)
)

// loadPosts reads every post in dir, newest first. README.md and files whose
// name starts with an underscore (drafts) are left out.
func loadPosts(dir string) ([]Post, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}

	var posts []Post
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".md")
		if strings.HasPrefix(name, "_") || strings.EqualFold(name, "readme") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			log.Println("Error reading blog post:", err)
			continue
		}
		post, err := parsePost(name, source)
		if err != nil {
			log.Printf("Error rendering blog post %s: %v", file, err)
			continue
		}
		posts = append(posts, post)
	}

	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date.After(posts[j].Date) })
	return posts, nil
}

// parsePost turns one Markdown file into a Post. The first "# " heading is the
// title and leaves the body, since the page prints it above the post.
func parsePost(name string, source []byte) (Post, error) {
	post := Post{Slug: name}
	if m := datedFilename.FindStringSubmatch(name); m != nil {
		if date, err := time.Parse(time.DateOnly, m[1]); err == nil {
			post.Date, post.Slug = date, m[2]
		}
	}

	doc := markdown.Parser().Parse(text.NewReader(source))
	var title ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Heading:
			if n.Level == 1 && title == nil {
				title = n
				post.Title = plainText(n, source)
				continue
			}
			if id, ok := n.AttributeString("id"); ok && (n.Level == 2 || n.Level == 3) {
				post.Headings = append(post.Headings, PostHeading{
					ID: string(id.([]byte)), Text: plainText(n, source), Level: n.Level,
				})
			}
		case *ast.Paragraph:
			if post.Summary == "" {
				post.Summary = truncateWords(plainText(n, source), summaryLimit)
			}
		}
	}
	if title != nil {
		doc.RemoveChild(doc, title)
	}
	if post.Title == "" {
		post.Title = strings.ReplaceAll(post.Slug, "-", " ")
	}

	var buf bytes.Buffer
	if err := markdown.Renderer().Render(&buf, source, doc); err != nil {
		return Post{}, err
	}
	post.Content = template.HTML(buf.String())
	return post, nil
}

// plainText returns the words inside n without their Markdown.
func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			b.Write(n.Segment.Value(source))
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(n.Value)
		case *ast.AutoLink:
			b.Write(n.Label(source))
		case *ast.Image:
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// writing is every post, newest first: the files in blogDir and what's on
// Substack. A file wins when both have the same address.
func writing(fromSubstack []SubstackPost) []Post {
	posts, err := loadPosts(blogDir)
	if err != nil {
		log.Println("Error reading the blog folder:", err)
	}
	here := map[string]bool{}
	for _, p := range posts {
		here[p.Slug] = true
	}
	for _, s := range fromSubstack {
		if slug := s.Slug(); slug != "" && !here[slug] {
			posts = append(posts, s.post())
		}
	}
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date.After(posts[j].Date) })
	return posts
}

func (p SubstackPost) post() Post {
	return Post{
		Title: p.Title, Slug: p.Slug(), Date: p.Published, Summary: p.Excerpt(),
		Headings: p.Headings, Content: p.Content, Original: p.Link,
	}
}

// blogsHandler lists every post
func blogsHandler(w http.ResponseWriter, r *http.Request) {
	data := BlogsPageData{
		BasePageData: BasePageData{CurrentPage: "blogs"},
		Posts:        writing(substackFeed.Now()),
		SubscribeURL: subscribeURL,
	}
	if err := templates.ExecuteTemplate(w, "blogs.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// blogHandler displays one post. The slug is matched against the posts and
// never used as a file path.
func blogHandler(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/blog/")
	if slug == "" {
		http.Redirect(w, r, "/blogs", http.StatusMovedPermanently)
		return
	}

	post, from := findPost(slug, writing(substackFeed.Now()))
	if post == nil || post.Content == "" {
		// New on Substack, or the site just woke up. Wait for the full text.
		if p, ok := substackFeed.Find(slug); ok {
			full := p.post()
			post = &full
			_, from = findPost(slug, writing(substackFeed.Now()))
		}
	}
	switch {
	case post == nil:
		notFound(w, r)
		return
	case post.Content == "" && post.Original != "":
		http.Redirect(w, r, post.Original, http.StatusFound) // Substack isn't answering us
		return
	}

	data := BlogPageData{BasePageData: BasePageData{CurrentPage: "blogs"}, Post: *post, SubscribeURL: subscribeURL}
	data.Prev, data.Next = from[0], from[1]
	if err := templates.ExecuteTemplate(w, "blog.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// findPost returns the post at slug with the ones on either side of it.
func findPost(slug string, posts []Post) (post *Post, beside [2]*Post) {
	for i := range posts {
		if posts[i].Slug != slug {
			continue
		}
		if i > 0 {
			beside[0] = &posts[i-1]
		}
		if i+1 < len(posts) {
			beside[1] = &posts[i+1]
		}
		return &posts[i], beside
	}
	return nil, beside
}
