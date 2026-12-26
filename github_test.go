package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const sampleRepos = `[
	{"name":"alpha","html_url":"https://github.com/x/alpha","archived":false},
	{"name":"old","html_url":"https://github.com/x/old","archived":true}
]`

// fakeGitHub answers with a status, after an optional delay.
type fakeGitHub struct {
	*httptest.Server
	status atomic.Int64
	delay  atomic.Int64
	calls  atomic.Int64
}

func startFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{}
	f.status.Store(http.StatusOK)
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		select {
		case <-time.After(time.Duration(f.delay.Load())):
		case <-r.Context().Done():
			return
		}
		w.WriteHeader(int(f.status.Load()))
		io.WriteString(w, sampleRepos)
	}))
	t.Cleanup(func() {
		f.CloseClientConnections()
		f.Close()
	})
	return f
}

// testClock is a clock the test moves by hand.
type testClock struct{ offset atomic.Int64 }

func (c *testClock) now() time.Time          { return time.Unix(0, c.offset.Load()) }
func (c *testClock) advance(d time.Duration) { c.offset.Add(int64(d)) }

// newTestRepoCache is the production cache pointed at url, with a test clock
// and a short first wait.
func newTestRepoCache(url string) (*repoCache, *testClock) {
	clock := &testClock{}
	clock.offset.Store(time.Hour.Nanoseconds())
	c := newRepoCache(url)
	c.now = clock.now
	c.firstWait = 100 * time.Millisecond
	return c, clock
}

// settle waits for the refresh in flight, if any.
func settle(t *testing.T, c *repoCache) {
	t.Helper()
	c.mu.Lock()
	refreshing := c.refreshing
	c.mu.Unlock()
	if refreshing == nil {
		return
	}
	select {
	case <-refreshing:
	case <-time.After(5 * time.Second):
		t.Fatal("refresh never finished")
	}
}

func hasAlpha(repos []GitHubRepo) bool {
	return len(repos) == 1 && repos[0].Name == "alpha"
}

func TestFetchGitHubReposDropsArchived(t *testing.T) {
	repos, err := fetchGitHubRepos(startFakeGitHub(t).URL)
	if err != nil || !hasAlpha(repos) {
		t.Errorf("fetchGitHubRepos() = %+v, %v, want only alpha", repos, err)
	}
}

func TestFetchGitHubReposReportsFailures(t *testing.T) {
	f := startFakeGitHub(t)
	for _, status := range []int{http.StatusForbidden, http.StatusInternalServerError} {
		f.status.Store(int64(status))
		if _, err := fetchGitHubRepos(f.URL); err == nil {
			t.Errorf("status %d returned no error", status)
		}
	}
	if _, err := fetchGitHubRepos("http://" + refusedAddr(t)); err == nil {
		t.Error("refused connection returned no error")
	}
}

func TestRepoCacheServesFromMemoryWithinTTL(t *testing.T) {
	f := startFakeGitHub(t)
	c, clock := newTestRepoCache(f.URL)
	c.firstWait = 5 * time.Second

	for i := 0; i < 20; i++ {
		if repos := c.Repos(); !hasAlpha(repos) {
			t.Fatalf("Repos() = %+v, want alpha", repos)
		}
	}
	clock.advance(githubReposTTL - time.Second)
	c.Repos()
	if got := f.calls.Load(); got != 1 {
		t.Errorf("GitHub called %d times, want 1", got)
	}
}

func TestRepoCacheKeepsLastGoodListThroughFailures(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusInternalServerError} {
		f := startFakeGitHub(t)
		c, clock := newTestRepoCache(f.URL)
		c.Repos()
		settle(t, c)

		f.status.Store(int64(status))
		clock.advance(githubReposTTL)
		for i := 0; i < 5; i++ {
			if repos := c.Repos(); !hasAlpha(repos) {
				t.Fatalf("status %d: Repos() = %+v, want the last good list", status, repos)
			}
			settle(t, c)
		}
		if got := f.calls.Load(); got != 2 {
			t.Errorf("status %d: GitHub called %d times, want 2 (no retry on every view)", status, got)
		}

		f.status.Store(http.StatusOK)
		clock.advance(githubReposRetry)
		c.Repos()
		settle(t, c)
		if got := f.calls.Load(); got != 3 {
			t.Errorf("status %d: GitHub called %d times, want a retry after %v", status, got, githubReposRetry)
		}
	}
}

func TestRepoCacheServesStaleWhileGitHubHangs(t *testing.T) {
	f := startFakeGitHub(t)
	c, clock := newTestRepoCache(f.URL)
	c.firstWait = 5 * time.Second
	c.Repos()

	f.delay.Store(int64(time.Hour))
	clock.advance(githubReposTTL)

	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !hasAlpha(c.Repos()) {
				t.Error("a view lost the repo list while GitHub hung")
			}
		}()
	}
	wg.Wait()
	if took := time.Since(start); took > time.Second {
		t.Errorf("50 views took %v while GitHub hung", took)
	}
	time.Sleep(50 * time.Millisecond)
	if got := f.calls.Load(); got > 2 {
		t.Errorf("GitHub called %d times, want one refresh in flight", got-1)
	}
}

func TestRepoCacheFirstViewWaitIsBounded(t *testing.T) {
	f := startFakeGitHub(t)
	f.delay.Store(int64(300 * time.Millisecond))
	c, _ := newTestRepoCache(f.URL)

	start := time.Now()
	if repos := c.Repos(); len(repos) != 0 {
		t.Errorf("Repos() = %+v before GitHub answered", repos)
	}
	if took := time.Since(start); took < c.firstWait {
		t.Errorf("first view waited %v, want %v", took, c.firstWait)
	}

	// The slow answer still lands, for the next view.
	settle(t, c)
	if repos := c.Repos(); !hasAlpha(repos) {
		t.Errorf("Repos() = %+v, want alpha once the slow answer lands", repos)
	}
	if got := f.calls.Load(); got != 1 {
		t.Errorf("GitHub called %d times, want 1", got)
	}
}

func TestRepoCacheFirstViewWithGitHubDownThenRecovers(t *testing.T) {
	c, clock := newTestRepoCache("")
	var up atomic.Bool
	var calls atomic.Int64
	c.fetch = func() ([]GitHubRepo, error) {
		calls.Add(1)
		if !up.Load() {
			return nil, errors.New("down")
		}
		return []GitHubRepo{{Name: "alpha"}}, nil
	}
	c.firstWait = 5 * time.Second

	for i := 0; i < 5; i++ {
		if repos := c.Repos(); len(repos) != 0 {
			t.Fatalf("Repos() = %+v with GitHub down", repos)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("GitHub called %d times, want 1 until the retry is due", got)
	}

	up.Store(true)
	clock.advance(githubReposRetry)
	if repos := c.Repos(); !hasAlpha(repos) {
		t.Errorf("Repos() = %+v, want alpha once GitHub is back", repos)
	}
}

func TestProjectsPageUsesCachedRepos(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeGitHub(t)
	githubRepos, _ = newTestRepoCache(f.URL)
	githubRepos.firstWait = 5 * time.Second
	t.Cleanup(func() { githubRepos = nil })

	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		projectsHandler(w, httptest.NewRequest("GET", "/projects", nil))
		if !strings.Contains(w.Body.String(), "https://github.com/x/alpha") {
			t.Fatal("projects page is missing the repo")
		}
	}
	if got := f.calls.Load(); got != 1 {
		t.Errorf("3 views made %d GitHub calls, want 1", got)
	}
}
