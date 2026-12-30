package main

import (
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleFeed = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
<channel>
	<title><![CDATA[Wyat Does A Thing]]></title>
	<link>https://wyatdoesathing.substack.com</link>
	<description><![CDATA[Notes on building things]]></description>
	<item>
		<title><![CDATA[Shipping beats planning]]></title>
		<link>https://wyatdoesathing.substack.com/p/shipping-beats-planning</link>
		<description><![CDATA[<p>A short note on why I stopped writing specs.</p>]]></description>
		<pubDate>Tue, 12 Aug 2026 14:03:11 GMT</pubDate>
	</item>
	<item>
		<title><![CDATA[On reading the manual]]></title>
		<link>https://wyatdoesathing.substack.com/p/on-reading-the-manual</link>
		<description><![CDATA[<p>Turns out it was documented.</p>]]></description>
		<pubDate>Mon, 04 Aug 2026 09:00:00 +0000</pubDate>
	</item>
</channel>
</rss>`

func TestParseSubstackFeedExtractsPosts(t *testing.T) {
	posts, err := parseSubstackFeed([]byte(sampleFeed))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("len(posts) = %d, want 2", len(posts))
	}

	got := posts[0]
	if got.Title != "Shipping beats planning" {
		t.Errorf("Title = %q, want %q", got.Title, "Shipping beats planning")
	}
	if got.Link != "https://wyatdoesathing.substack.com/p/shipping-beats-planning" {
		t.Errorf("Link = %q, want the post permalink", got.Link)
	}
	want := time.Date(2026, time.August, 12, 14, 3, 11, 0, time.UTC)
	if !got.Published.Equal(want) {
		t.Errorf("Published = %v, want %v", got.Published, want)
	}
}

func TestParseSubstackFeedParsesNumericTimezoneOffset(t *testing.T) {
	posts, err := parseSubstackFeed([]byte(sampleFeed))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}

	// Substack emits both "GMT" and "+0000" forms; the second item uses "+0000".
	want := time.Date(2026, time.August, 4, 9, 0, 0, 0, time.UTC)
	if !posts[1].Published.Equal(want) {
		t.Errorf("Published = %v, want %v", posts[1].Published, want)
	}
}

func TestParseSubstackFeedStripsHTMLFromDescription(t *testing.T) {
	posts, err := parseSubstackFeed([]byte(sampleFeed))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}

	want := "A short note on why I stopped writing specs."
	if posts[0].Description != want {
		t.Errorf("Description = %q, want %q", posts[0].Description, want)
	}
}

func TestParseSubstackFeedSortsNewestFirst(t *testing.T) {
	// Same feed with the items in reverse chronological disorder.
	outOfOrder := `<?xml version="1.0"?><rss version="2.0"><channel>
		<item><title>older</title><link>a</link><pubDate>Mon, 04 Aug 2026 09:00:00 GMT</pubDate></item>
		<item><title>newer</title><link>b</link><pubDate>Tue, 12 Aug 2026 09:00:00 GMT</pubDate></item>
	</channel></rss>`

	posts, err := parseSubstackFeed([]byte(outOfOrder))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}
	if posts[0].Title != "newer" {
		t.Errorf("posts[0].Title = %q, want %q", posts[0].Title, "newer")
	}
}

func TestParseSubstackFeedEmptyChannelIsNotAnError(t *testing.T) {
	empty := `<?xml version="1.0"?><rss version="2.0"><channel>
		<title>Wyat Does A Thing</title></channel></rss>`

	posts, err := parseSubstackFeed([]byte(empty))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}
	if len(posts) != 0 {
		t.Fatalf("len(posts) = %d, want 0", len(posts))
	}
}

func TestParseSubstackFeedRejectsNonFeedBody(t *testing.T) {
	// A publication with no posts redirects to an HTML profile page.
	_, err := parseSubstackFeed([]byte("<!DOCTYPE html><html><body>profile</body></html>"))
	if err == nil {
		t.Fatal("parseSubstackFeed(html) returned nil error, want an error")
	}
}

// --- cache -------------------------------------------------------------

func TestSubstackCacheServesFromCacheWithinTTL(t *testing.T) {
	calls := 0
	now := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	c := &substackCache{
		ttl: 30 * time.Minute,
		now: func() time.Time { return now },
		fetch: func() ([]SubstackPost, error) {
			calls++
			return []SubstackPost{{Title: "one"}}, nil
		},
	}

	c.Posts()
	now = now.Add(29 * time.Minute)
	posts := c.Posts()

	if calls != 1 {
		t.Errorf("fetch called %d times, want 1", calls)
	}
	if len(posts) != 1 || posts[0].Title != "one" {
		t.Errorf("Posts() = %+v, want the cached post", posts)
	}
}

func TestSubstackCacheRefetchesAfterTTL(t *testing.T) {
	calls := 0
	now := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	c := &substackCache{
		ttl: 30 * time.Minute,
		now: func() time.Time { return now },
		fetch: func() ([]SubstackPost, error) {
			calls++
			return []SubstackPost{{Title: "fresh"}}, nil
		},
	}

	c.Posts()
	now = now.Add(31 * time.Minute)
	c.Posts()

	if calls != 2 {
		t.Errorf("fetch called %d times, want 2", calls)
	}
}

func TestSubstackCacheServesStalePostsWhenFetchFails(t *testing.T) {
	now := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	fail := false
	c := &substackCache{
		ttl: 30 * time.Minute,
		now: func() time.Time { return now },
		fetch: func() ([]SubstackPost, error) {
			if fail {
				return nil, errors.New("substack is down")
			}
			return []SubstackPost{{Title: "good"}}, nil
		},
	}

	c.Posts()
	fail = true
	now = now.Add(31 * time.Minute)
	posts := c.Posts()

	if len(posts) != 1 || posts[0].Title != "good" {
		t.Errorf("Posts() = %+v, want the last good post to survive a failed refresh", posts)
	}
}

func TestSubstackCacheReturnsNoPostsWhenFetchFailsWithNothingCached(t *testing.T) {
	now := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	c := &substackCache{
		ttl: 30 * time.Minute,
		now: func() time.Time { return now },
		fetch: func() ([]SubstackPost, error) {
			return nil, errors.New("substack is down")
		},
	}

	if posts := c.Posts(); len(posts) != 0 {
		t.Fatalf("Posts() = %+v, want no posts", posts)
	}
}

func TestSubstackCacheDoesNotRetryFailedFetchUntilTTLExpires(t *testing.T) {
	calls := 0
	now := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	c := &substackCache{
		ttl: 30 * time.Minute,
		now: func() time.Time { return now },
		fetch: func() ([]SubstackPost, error) {
			calls++
			return nil, errors.New("substack is down")
		},
	}

	c.Posts()
	now = now.Add(1 * time.Minute)
	c.Posts()

	// A failing feed must not mean a blocking HTTP call on every page load.
	if calls != 1 {
		t.Errorf("fetch called %d times, want 1", calls)
	}
}

func TestParseSubstackFeedTruncatesLongDescription(t *testing.T) {
	// Substack often puts the whole post body in <description>.
	long := strings.Repeat("word ", 200)
	feed := `<?xml version="1.0"?><rss version="2.0"><channel><item>
		<title>long one</title><link>a</link>
		<description><![CDATA[<p>` + long + `</p>]]></description>
		<pubDate>Tue, 12 Aug 2026 09:00:00 GMT</pubDate>
	</item></channel></rss>`

	posts, err := parseSubstackFeed([]byte(feed))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}

	got := posts[0].Description
	if len(got) > 200 {
		t.Errorf("len(Description) = %d, want <= 200", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("Description = %q, want it to end with an ellipsis", got)
	}
	if strings.Contains(got, "wor…") {
		t.Errorf("Description = %q, want truncation on a word boundary", got)
	}
}

func TestParseSubstackFeedKeepsShortDescriptionIntact(t *testing.T) {
	posts, err := parseSubstackFeed([]byte(sampleFeed))
	if err != nil {
		t.Fatalf("parseSubstackFeed returned error: %v", err)
	}

	if strings.HasSuffix(posts[0].Description, "…") {
		t.Errorf("Description = %q, want no ellipsis on a short description", posts[0].Description)
	}
}

// --- handler wiring ----------------------------------------------------

// parseSiteTemplates loads the real templates the way main() does.
func parseSiteTemplates(t *testing.T) {
	t.Helper()
	funcMap := template.FuncMap{"currentYear": func() int { return 2026 }, "asset": assetURL, "tagSlug": tagSlug}
	templates = template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	template.Must(templates.ParseGlob("templates/partials/*.html"))
	template.Must(templates.ParseGlob("templates/finance/*.html"))
}

func stubSubstack(posts []SubstackPost, err error) {
	substackFeed = &substackCache{
		ttl:   time.Hour,
		now:   time.Now,
		fetch: func() ([]SubstackPost, error) { return posts, err },
	}
}

func getPage(t *testing.T, h http.HandlerFunc, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// twoPosts is a feed answer: a post that uses h1 inside, and an older one.
func twoPosts(t *testing.T) []SubstackPost {
	t.Helper()
	posts, err := parseSubstackFeed([]byte(`<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel>
	<item><title><![CDATA[Newer post]]></title><link>https://wyatdoesathing.substack.com/p/newer-post</link>
	<description><![CDATA[What the newer one is about.]]></description><pubDate>Sun, 23 Aug 2026 19:23:01 GMT</pubDate>
	<content:encoded><![CDATA[<h1>Intro</h1><p>It&#8217;s <em>fine</em>.</p><h2><strong>Claude</strong></h2><p>Two</p><p></p>
	<div class="captioned-image-container"><figure><a href="https://substackcdn.com/image/fetch/x.png"><div><picture><source srcset="x"><img src="https://substackcdn.com/image/fetch/x.png" width="10" height="5" onerror="alert(1)" alt=""></picture><div class="image-link-expand"><button><svg><path d="M0 0"></path></svg></button></div></div></a></figure></div>
	<div class="subscription-widget-wrap-editor"><p class="cta-caption">okay bye.</p><form><input type="email"></form></div>
	<p class="button-wrapper"><a class="button" href="https://x.com"><span>Share</span></a></p><a href="javascript:alert(1)">bad</a><script>alert(1)</script>]]></content:encoded></item>
	<item><title><![CDATA[Older post]]></title><link>https://wyatdoesathing.substack.com/p/older-post</link>
	<description><![CDATA[Pt. ]]></description><pubDate>Sun, 12 Apr 2026 18:31:35 GMT</pubDate>
	<content:encoded><![CDATA[<h2><strong>Pt. 1</strong></h2><p>Run ` + "`git push`" + ` by calling ` + "`Exists" + ` on it.</p><pre class="shiki"><code class="language-go">if a &lt; b {
	return "` + "`x`" + `"
}</code></pre><p>---</p>]]></content:encoded></item>
	</channel></rss>`))
	if err != nil {
		t.Fatal(err)
	}
	return posts
}

func TestBlogListsPostsThatOpenHere(t *testing.T) {
	parseSiteTemplates(t)
	stubSubstack(twoPosts(t), nil)
	substackFeed.Posts()

	page := getPage(t, blogsHandler, "/blogs").Body.String()
	for _, want := range []string{`href="/blog/newer-post"`, `href="/blog/older-post"`, "Aug 23, 2026", "What the newer one is about.", subscribeURL} {
		if !strings.Contains(page, want) {
			t.Errorf("the list is missing %q", want)
		}
	}
	if strings.Contains(page, "Pt.") || strings.Contains(page, "/p/") {
		t.Error("the list shows a stray excerpt or still sends people to Substack")
	}
}

func TestSubstackPostReadsHereInFull(t *testing.T) {
	parseSiteTemplates(t)
	stubSubstack(twoPosts(t), nil)

	page := getPage(t, blogHandler, "/blog/newer-post").Body.String()
	for _, want := range []string{
		`<link rel="canonical" href="https://wyatdoesathing.substack.com/p/newer-post">`,
		`<h2 id="intro">Intro</h2><p>It’s <em>fine</em>.</p><h3 id="claude"><strong>Claude</strong></h3>`,
		`<a href="#intro">Intro</a>`,
		`<img src="https://substackcdn.com/image/fetch/x.png" width="10" height="5"`,
		`<p><a href="` + subscribeURL + `">okay bye.</a></p>`,
		`href="/blog/older-post"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the post is missing %q", want)
		}
	}
	for _, bad := range []string{"alert(1)", "onerror", "Share", "image-link", "<p></p>"} {
		if strings.Contains(page, bad) {
			t.Errorf("the post still holds %q", bad)
		}
	}

	page = getPage(t, blogHandler, "/blog/older-post").Body.String()
	for _, want := range []string{
		"<code>git push</code> by calling `Exists on it.",
		"<pre><code>if a &lt; b {\n\treturn &#34;`x`&#34;\n}</code></pre><hr/>",
		`href="/blog/newer-post"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the older post is missing %q", want)
		}
	}
}

func TestPostGoesToSubstackWhenItsFeedIsDown(t *testing.T) {
	parseSiteTemplates(t)
	substackFeed = newSubstackCache("", time.Hour)
	substackFeed.fetch = func() ([]SubstackPost, error) { return nil, errors.New("substack is down") }

	rec := getPage(t, blogHandler, "/blog/git-is-just-a-key-value-store")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != firstPosts[1].Link {
		t.Errorf("got %d to %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := getPage(t, blogHandler, "/blog/first-post"); rec.Code != http.StatusNotFound {
		t.Errorf("a post that was taken down answers %d", rec.Code)
	}
}

func TestBlogsHandlerRendersEmptyStateWhenSubstackIsDown(t *testing.T) {
	parseSiteTemplates(t)
	stubSubstack(nil, errors.New("substack is down"))
	if page := getPage(t, blogsHandler, "/blogs").Body.String(); !strings.Contains(page, "Nothing yet.") {
		t.Error("body missing the empty state")
	}
}

func TestNowNeverWaitsAndAlwaysHasPosts(t *testing.T) {
	c := newSubstackCache("", time.Minute)
	slow, news := make(chan struct{}), []SubstackPost{{Title: "New"}}
	c.fetch = func() ([]SubstackPost, error) { <-slow; return news, nil }
	if got := c.Now(); len(got) != len(firstPosts) {
		t.Fatalf("before Substack answers: %d posts, want %d", len(got), len(firstPosts))
	}
	close(slow)
	c.Posts()
	if got := c.Now(); len(got) != 1 || got[0].Title != "New" {
		t.Errorf("after Substack answers: %v", got)
	}
}
