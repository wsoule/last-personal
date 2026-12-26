package main

import (
	"log"
	"sync"
	"time"
)

const (
	// githubReposURL lists the public repos shown on the projects page.
	githubReposURL = "https://api.github.com/users/wsoule/repos?sort=updated&per_page=100"
	// githubReposTTL bounds how often the repo list is refetched.
	githubReposTTL = 10 * time.Minute
	// githubReposRetry is the wait after a failed fetch. GitHub allows 60
	// unauthenticated calls an hour, so failures must not retry on every view.
	githubReposRetry = time.Minute
	// githubReposFirstWait is how long a view waits when there is no list yet.
	githubReposFirstWait = 2 * time.Second
)

// repoCache serves the GitHub repo list from memory. An expired list is still
// served while one background refresh runs, and a failed refresh keeps it.
type repoCache struct {
	mu         sync.Mutex
	repos      []GitHubRepo
	loaded     bool          // a fetch has succeeded
	nextFetch  time.Time     // zero until the first fetch
	refreshing chan struct{} // closed when the refresh in flight ends, else nil

	firstWait time.Duration
	now       func() time.Time
	fetch     func() ([]GitHubRepo, error)
}

// newRepoCache builds a cache backed by the repo list at url.
func newRepoCache(url string) *repoCache {
	return &repoCache{
		firstWait: githubReposFirstWait,
		now:       time.Now,
		fetch:     func() ([]GitHubRepo, error) { return fetchGitHubRepos(url) },
	}
}

// Repos returns the last good list, starting a refresh if it has expired. It
// only waits, up to firstWait, when no list has been fetched yet.
func (c *repoCache) Repos() []GitHubRepo {
	c.mu.Lock()
	if c.refreshing == nil && !c.now().Before(c.nextFetch) {
		c.refreshing = make(chan struct{})
		go c.refresh(c.refreshing)
	}
	repos, loaded, refreshing := c.repos, c.loaded, c.refreshing
	c.mu.Unlock()

	if loaded || refreshing == nil {
		return repos
	}

	select {
	case <-refreshing:
	case <-time.After(c.firstWait):
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.repos
}

// refresh fetches the list once and closes done.
func (c *repoCache) refresh(done chan struct{}) {
	repos, err := c.fetch()

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		log.Println("Error refreshing GitHub repos:", err)
		c.nextFetch = c.now().Add(githubReposRetry)
	} else {
		c.repos, c.loaded = repos, true
		c.nextFetch = c.now().Add(githubReposTTL)
	}
	c.refreshing = nil
	close(done)
}
