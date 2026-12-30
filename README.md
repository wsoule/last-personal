# Personal Website

A personal website built with Go, MongoDB, and WebSockets, in the same look as [riffle.works](https://riffle.works).

## Features

- **About Section**: Headshot, bio, and professional experience
- **Real-time Webhook Counter**: WebSocket-powered counter with optimistic UI updates that syncs across all browsers instantly
- **GitHub Repositories**: A short hand-picked list, kept in `goodRepos` in `main.go`
- **Taste matrix**: Everything `loggitUser` (in `loggit.go`) has placed on Loggit by enjoyment and quality, with zoom (`matrix.go`, `static/matrix.js`). It refreshes in the background and hides itself when Loggit can't be reached
- **Blog**: Markdown files in `blogs/`, plus every Substack post, readable here. [How to add a post](blogs/README.md)
- **Small surprises**: A few things to find by poking around, in `static/eggs.js`, `static/pond.js` and `eggs.go`
- **Quick to wake**: The page never waits for MongoDB or Loggit. If either is still waking, the counters, quotes and matrix fill themselves in a moment later (`numbers.go`, `matrixHandler`). Text goes out gzipped and versioned files are cached for a year (`delivery.go`)
- **Quotes System**: User-submitted quotes with local timezone display. [Jev](https://docs.typesafe.ai) checks each one before it shows (`jev.go`). Denied, unsure and unchecked quotes stay in the database, hidden: set a quote's `status` to `approved` to show it
- **Resume Download**: PDF resume link
- **Rate Limiting**: Spam protection on quote submissions

## Tech Stack

- **Backend**: Go with modular architecture
- **Database**: MongoDB
- **Real-time**: WebSockets (gorilla/websocket)
- **Frontend**: Vanilla JavaScript, HTML (no frameworks)
- **Deployment**: Railway-ready

## Project Structure

```
.
├── main.go                 # Main application setup & home handler
├── blog.go                 # Blog list and post pages
├── blogs/                  # One Markdown file per post
├── counter.go              # Webhook counter feature & handlers
├── quotes.go               # Quote submission feature
├── jev.go                  # Jev's verdict on each new quote
├── websocket.go            # WebSocket hub for real-time updates
├── middleware.go           # Rate limiting middleware
├── templates/
│   └── index.html         # HTML template with WebSocket client
├── static/
│   ├── headshot.jpg       # Profile photo
│   └── wyat_resume.pdf    # Resume PDF
├── go.mod                 # Go dependencies
└── README.md              # This file
```

## Running Locally

1. **Install Dependencies**:
   ```bash
   go mod download
   ```

2. **Set up MongoDB** (or set the `MONGO_URI` environment variable):
   ```bash
   export MONGO_URI="mongodb://localhost:27017"
   ```

3. **Run the application**:
   ```bash
   go run .
   ```

   **Note**: Use `go run .` (not `go run main.go`) to compile all Go files together.

4. **Visit**: `http://localhost:8080`

## Deploying to Railway

1. Set up MongoDB database (Railway offers MongoDB as an add-on)

2. Set environment variables in Railway:
   - `MONGO_URI`: Your MongoDB connection string
   - `TYPESAFE_API_KEY`: For Jev. Without it, new quotes wait, hidden, and are checked once it's set
   - `PORT`: Automatically set by Railway

3. Deploy your code to Railway

## MongoDB Collections

The application uses three collections:

- **`counters`**: Stores webhook and page view counters
  - Document with `_id: "webhook"` for webhook counter
  - Document with `_id: "pageviews"` for page view counter

- **`quotes`**: Stores user-submitted quotes with name, quote text, timestamp, and Jev's `status` and `scores`

## How Real-time Updates Work

The site uses WebSockets for instant synchronization:

1. **Client connects** → WebSocket established on page load
2. **User clicks increment/decrement** → UI updates instantly (optimistic)
3. **Server updates MongoDB** → Broadcasts new count to all connected clients
4. **All browsers sync** → Everyone sees the update within milliseconds

### Optimistic Updates
- Counter updates immediately on click before server confirmation
- Pending requests tracked to prevent race conditions during lag
- Graceful error handling with automatic revert on failure

## Rate Limiting

Rate limiting is applied per IP address:

- **Quote submissions**: 5 requests per minute (prevents spam)
- **All other endpoints**: No rate limiting for optimal UX

Rate limiting works correctly with proxies/load balancers by checking `X-Forwarded-For` and `X-Real-IP` headers.

## Customization

1. **Replace headshot**: Add your photo at `static/headshot.jpg`
2. **Replace resume**: Add your PDF at `static/wyat_resume.pdf`
3. **Update experience**: Edit the Jobs section in `templates/index.html`. Projects are in `work.go`, `main.go` and `pages.go`; each has its own page at `/projects/<slug>`
4. **Change GitHub username**: Update `wsoule` in `main.go` line 140

## Dependencies

- `go.mongodb.org/mongo-driver` - MongoDB driver
- `github.com/gorilla/websocket` - WebSocket support
- `golang.org/x/time/rate` - Rate limiting

## Fonts and pictures

Young Serif (titles), Libre Franklin (text) and JetBrains Mono (code) are served from `static/fonts` under the SIL Open Font License, included there. The earlier fonts are kept there as backups: Literata, Big Shoulders and Archivo. To go back, add an `@font-face` line and change `--text` at the top of `static/style.css`.

The pictures in `static/art` are public domain or CC0:

- [When Mules Wear Diamonds](https://commons.wikimedia.org/wiki/File:Charles_M._Russell_%E2%80%93_When_Mules_Wear_Diamonds_(1921).jpg), Charles M. Russell, 1921
- [Leaping Trout](https://clevelandart.org/art/1973.142), Winslow Homer, 1889, Cleveland Museum of Art. The trout that swims down the side as you scroll (`static/trout.js`) is cut out of it
- [Barn in the mountains](https://commons.wikimedia.org/wiki/File:Barn_in_the_mountains_(Unsplash).jpg), photograph by adrian aows

## License

Copyright © 2025 Wyat
