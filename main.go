package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client       *mongo.Client
	db           *mongo.Database
	templates    *template.Template
	hub          *Hub
	substackFeed *substackCache
	loggitLogs   *loggitShelf[[]LoggitLog]
	loggitMatrix *loggitShelf[*LoggitMatrix]
)

const (
	// substackURL is the publication home; the feed lives at /feed.
	substackURL = "https://wyatdoesathing.substack.com"
	// substackFeedTTL bounds how often the live feed is refetched.
	substackFeedTTL = 30 * time.Minute
	// homeDataTimeout bounds all the home page's MongoDB calls together, so a
	// database outage costs a visitor seconds instead of 30s per call.
	homeDataTimeout = 2 * time.Second
)

// Repo is one hand-picked GitHub repository on the projects page.
type Repo struct {
	Name        string
	Description string
	Language    string
}

// BasePageData contains common fields for all page templates
type BasePageData struct {
	CurrentPage string
}

// PageData represents the data passed to the home page template
type PageData struct {
	BasePageData
	Name          string
	WebhookCount  int
	PageViewCount int
	TotalClicks   int
	Quotes        []Quote
	Work          WorkList
	Apps          WorkList
	Night         bool // the sun is down in Michigan
	Logs          []LoggitLog
	Matrix        *LoggitMatrix
	LogsURL       string
}

// Project represents a showcase project with optional live preview
type Project struct {
	Name        string
	Slug        string // anchor id, must match the page-toc link
	Description string
	Tech        []string
	GitHubURL   string
	LiveURL     string
	AppStoreURL string // empty means not shipped on the App Store
	IframeURL   string // empty means no live preview
}

// ProjectsPageData represents data passed to the projects page
type ProjectsPageData struct {
	BasePageData
	Projects []Project
	Repos    []Repo
}

// LifePageData represents data passed to the life/personal page
type LifePageData struct {
	BasePageData
}

func main() {
	// The host puts an idle site to sleep, so every quiet spell ends in a fresh
	// start. Ask Loggit first, while everything else gets going.
	loggitLogs = newLoggitShelf(loggitUser, loggitLogsPage, parseLogs)
	loggitLogs.Value()
	loggitMatrix = newLoggitShelf(loggitUser, "matrix", parseMatrix)
	loggitMatrix.Value()

	// Get MongoDB URI from environment
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	// Connect to MongoDB with connection pooling for concurrency
	var err error
	clientOptions := options.Client().
		ApplyURI(mongoURI).
		SetMaxPoolSize(100). // Max 100 concurrent connections
		SetMinPoolSize(10)   // Keep 10 warm connections

	client, err = mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		client.Disconnect(ctx)
	}()

	// Test connection
	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal("Could not connect to MongoDB:", err)
	}

	db = client.Database("personal_website")

	// Initialize counters if they don't exist
	initializeCounters()

	// Parse templates (main templates, partials, and finance)
	funcMap := template.FuncMap{
		"currentYear": func() int { return time.Now().Year() },
		"asset":       assetURL,
	}
	templates = template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	template.Must(templates.ParseGlob("templates/partials/*.html"))
	template.Must(templates.ParseGlob("templates/finance/*.html"))

	// Initialize and start WebSocket hub
	hub = NewHub()
	go hub.Run()

	// Warm the Substack feed cache off the startup path so a slow or
	// unreachable feed never delays the server coming up.
	substackFeed = newSubstackCache(substackURL+"/feed", substackFeedTTL)
	go substackFeed.Posts()

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/increment", incrementHandler)
	http.HandleFunc("/decrement", decrementHandler)
	http.HandleFunc("/quote", rateLimitMiddleware(quoteHandler, 5)) // 5 requests per minute
	http.HandleFunc("/ws", wsHandler)
	http.HandleFunc("/trout", tallyHandler(troutCaught))
	http.HandleFunc("/respects", tallyHandler(respectsPaid))
	http.HandleFunc("/blogs", blogsHandler)
	http.HandleFunc("/blog/", blogHandler)
	http.HandleFunc("/projects", projectsHandler)
	http.HandleFunc("/life", lifeHandler)

	// Finance calculator pages
	http.HandleFunc("/finance", financeIndexHandler)
	http.HandleFunc("/finance/investment", financeInvestmentHandler)
	http.HandleFunc("/finance/return", financeReturnHandler)
	http.HandleFunc("/finance/loan", financeLoanHandler)
	http.HandleFunc("/finance/savings-goal", financeSavingsGoalHandler)
	http.HandleFunc("/finance/contribution-growth", financeContributionGrowthHandler)
	http.HandleFunc("/finance/fire", financeFIREHandler)
	http.HandleFunc("/finance/inflation", financeInflationHandler)
	http.HandleFunc("/finance/debt", financeDebtHandler)

	// Finance calculator APIs
	http.HandleFunc("/api/investment-calc", rateLimitMiddleware(investmentCalcHandler, 10))
	http.HandleFunc("/api/return-calc", returnCalcHandler)
	http.HandleFunc("/api/loan-comparison", loanComparisonHandler)
	http.HandleFunc("/api/savings-goal", savingsGoalHandler)
	http.HandleFunc("/api/contribution-growth", contributionGrowthHandler)
	http.HandleFunc("/api/fire-calc", fireCalcHandler)
	http.HandleFunc("/api/inflation-calc", inflationCalcHandler)
	http.HandleFunc("/api/debt-calc", debtCalcHandler)
	http.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/robots.txt")
	})
	http.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/sitemap.xml")
	})
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Give Loggit a moment, so the visitor who woke the site sees its sections too.
	deadline := time.Now().Add(loggitStartWait)
	loggitLogs.Wait(time.Until(deadline))
	loggitMatrix.Wait(time.Until(deadline))

	stop, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer done()
	log.Printf("Server starting on port %s...", port)
	if err := serve(stop, &http.Server{Addr: ":" + port}); err != nil {
		log.Fatal(err)
	}
}

// serve runs the server until stop, then lets open requests finish and returns
// nil. Without this, being put to sleep looks like a crash to the host.
func serve(stop context.Context, server *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-stop.Done():
	}
	log.Println("Asked to stop, finishing up")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println("Some requests were cut off:", err)
	}
	return nil
}

// homeHandler renders the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		notFound(w, r)
		return
	}

	// One deadline for everything below: calls that miss it leave their part
	// of the page empty.
	ctx, cancel := context.WithTimeout(context.Background(), homeDataTimeout)
	defer cancel()

	// Increment page view counter
	countersCollection := db.Collection("counters")
	_, err := countersCollection.UpdateOne(
		ctx,
		bson.M{"_id": "pageviews"},
		bson.M{"$inc": bson.M{"count": 1}},
	)
	if err != nil {
		log.Println("Error incrementing page views:", err)
	}

	// Get webhook counter
	var webhookCounter Counter
	err = countersCollection.FindOne(ctx, bson.M{"_id": "webhook"}).Decode(&webhookCounter)
	if err != nil {
		log.Println("Error getting webhook counter:", err)
		webhookCounter.Count = 0
	}

	// Get page view counter
	var pageViewCounter Counter
	err = countersCollection.FindOne(ctx, bson.M{"_id": "pageviews"}).Decode(&pageViewCounter)
	if err != nil {
		log.Println("Error getting page view counter:", err)
		pageViewCounter.Count = 0
	}

	// Get total clicks counter
	var totalClicksCounter Counter
	err = countersCollection.FindOne(ctx, bson.M{"_id": "totalClicks"}).Decode(&totalClicksCounter)
	if err != nil {
		log.Println("Error getting total clicks counter:", err)
		totalClicksCounter.Count = 0
	}

	// Get quotes
	quotesCollection := db.Collection("quotes")
	cursor, err := quotesCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}))
	quotes := []Quote{}
	if err == nil {
		defer cursor.Close(ctx)
		cursor.All(ctx, &quotes)
	}

	// Render template
	data := PageData{
		BasePageData:  BasePageData{CurrentPage: "home"},
		Name:          "Wyat",
		WebhookCount:  webhookCounter.Count,
		PageViewCount: pageViewCounter.Count,
		TotalClicks:   totalClicksCounter.Count,
		Quotes:        quotes,
		Work:          WorkList{ID: "work", Title: "Work", Items: workItems()},
		Apps:          WorkList{ID: "apps", Title: "Personal apps", Items: personalApps()},
		Night:         isNight(time.Now()),
		Logs:          loggitLogs.Value(),
		Matrix:        loggitMatrix.Value(),
		LogsURL:       loggitSite + "/users/" + loggitUser,
	}

	err = templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// showcaseProjects returns the hand-curated project list, newest first.
// These are separate from goodRepos: several live in private repos.
func showcaseProjects() []Project {
	return []Project{
		{
			Name:        "Rankodex",
			Slug:        "rankodex",
			Description: "Rank, compare and overlay thousands of statistics about countries, US states, cities and counties. Every matchup gets a head-to-head page — California vs Texas, USA vs China — with a plain answer, per-category leads and the biggest gaps, plus correlations between any two metrics. Every page is prerendered to static HTML.",
			Tech:        []string{"TanStack Start", "React", "TypeScript", "Bun"},
			GitHubURL:   "https://github.com/wsoule/world-data",
			LiveURL:     "https://rankodex.com",
			// rankodex.com sends frame-ancestors 'self'; a preview would render blank.
		},
		{
			Name:        "Dispatch",
			Slug:        "dispatch",
			Description: "Mission control for teams running coding agents. Everyone shares the same tasks, and each agent gets its own copy of the code. Agents are limited to the paths their task declares, with budget caps, verify gates, and human-gated scope escalation.",
			Tech:        []string{"Tauri", "Rust", "TypeScript", "Bun"},
			LiveURL:     "https://dispatch.foo",
			IframeURL:   "https://dispatch.foo",
		},
		{
			Name:        "Loggit",
			Slug:        "loggit",
			Description: "One library for everything you watch, read and play — films, TV, books, video games and board games, each placed on a taste matrix: how much you enjoyed it against how good it is. Recommendations mix every format, every title shows where your friends placed it, and boards are shared with the people you watch and play with.",
			Tech:        []string{"React Native", "Expo", "Fastify", "PostgreSQL"},
			LiveURL:     "https://useloggit.app",
			AppStoreURL: "https://apps.apple.com/us/app/loggit-movies-books-games/id6766703437",
			// useloggit.app sends frame-ancestors 'self'; a preview would render blank.
		},
		{
			Name:        "ngmi",
			Slug:        "ngmi",
			Description: "Global leaderboards for GitHub PR review time. You could search any public repo, user, or org and see avg/fastest/slowest merge times, top reviewers, and recent PRs, while a BFS crawler kept expanding coverage. The site is offline now.",
			Tech:        []string{"Go", "PostgreSQL", "Redis", "HTMX"},
		},
		{
			Name:        "Audioparrot",
			Slug:        "audioparrot",
			Description: "Brass Raven's audiobook platform, no longer running. It had multi-provider TTS (OpenAI, ElevenLabs, Google, local Piper), per-character voice profiles, async chapter processing, and M4B export with chapter markers.",
			Tech:        []string{"Python", "RabbitMQ", "Redis", "FastAPI"},
			GitHubURL:   "",
			LiveURL:     "",
			IframeURL:   "",
		},
		{
			Name:        "Query",
			Slug:        "query",
			Description: "Desktop SQL client built with Tauri and React. Monaco editor with IntelliSense (tables, columns, keywords), schema browser, query history, saved queries, command palette, and OS keychain for passwords.",
			Tech:        []string{"Tauri", "Rust", "React", "TypeScript"},
			GitHubURL:   "https://github.com/wsoule/Query",
			LiveURL:     "",
			IframeURL:   "",
		},
	}
}

// goodRepos returns the public repositories worth showing. It is kept by hand
// so tests, tutorials, forks and empty repos on GitHub never reach the page.
func goodRepos() []Repo {
	return []Repo{
		{Name: "Query", Language: "TypeScript", Description: "Open source database client. Fast and developer focused."},
		{Name: "Write", Language: "Swift", Description: "A dead-simple Markdown writing app for macOS."},
		{Name: "torrent-client", Language: "Go", Description: "A full BitTorrent client: peer-to-peer networking, concurrent downloads and binary protocol parsing."},
		{Name: "linear-tui", Language: "TypeScript", Description: "A keyboard-first Linear client for the terminal, built with Bun, React, OpenTUI and the Linear SDK."},
		{Name: "railway-doctor", Language: "TypeScript", Description: "A command-line tool that checks a project for common configuration mistakes before you deploy it to Railway."},
		{Name: "dotfiles-cli", Language: "Go", Description: "Manages dotfiles across machines with Git-backed sync and templating. Installs with Homebrew."},
		{Name: "tmpl", Language: "Go", Description: "Copies a project template into a folder, then lets Claude finish the setup."},
		{Name: "last-personal", Language: "Go", Description: "This site."},
	}
}

// URL is the repository's page on GitHub.
func (r Repo) URL() string {
	return "https://github.com/wsoule/" + r.Name
}

// projectsHandler renders the projects showcase page
func projectsHandler(w http.ResponseWriter, r *http.Request) {
	data := ProjectsPageData{
		BasePageData: BasePageData{CurrentPage: "projects"},
		Projects:     showcaseProjects(),
		Repos:        goodRepos(),
	}

	err := templates.ExecuteTemplate(w, "projects.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// lifeHandler renders the personal/life page
func lifeHandler(w http.ResponseWriter, r *http.Request) {
	data := LifePageData{
		BasePageData: BasePageData{CurrentPage: "life"},
	}

	err := templates.ExecuteTemplate(w, "life.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
