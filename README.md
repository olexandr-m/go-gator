# gator

A CLI tool written in Go for aggregating and reading RSS feeds from the terminal. Uses PostgreSQL to store users, feeds, and posts.

## Prerequisites

You need to have these installed before running `gator`:

- [Go](https://go.dev) (1.22+)
- [PostgreSQL](https://postgresql.org)
- [Goose](https://github.com) (to run database migrations)

## Installation

Install the binary using `go install`:

```bash
go install ://github.com/olexandr-m/go-gator
```

Make sure `$GOPATH/bin` (usually `~/go/bin`) is in your `PATH` so you can run `gator` from anywhere.

## Setup

1. **Create the database:**

   ```bash
   psql -U postgres -c "CREATE DATABASE gator;"
   ```

2. **Run the migrations:**
   Clone the repo, head into `sql/schema`, and run Goose:

   ```bash
   cd gator/sql/schema
   goose postgres "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable" up
   ```

3. **Create the config file:**
   Create `~/.gatorconfig.json` and add your Postgres connection string:
   ```json
   {
     "db_url": "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable"
   }
   ```

## Usage

Once installed, run `gator` directly from your terminal:

```bash
# Register a user and log in
gator register alice

# Switch users
gator login alice

# Add a feed (this also follows it automatically)
gator addfeed "Hacker News" "https://ycombinator.com"

# List all feeds or only the ones you follow
gator feeds
gator following

# Follow or unfollow an existing feed
gator follow "https://techcrunch.com"
gator unfollow "https://techcrunch.com"

# Start scraping feeds on a timer (Ctrl+C to stop)
gator agg 1m

# Read saved posts (defaults to 2 if no limit is passed)
gator browse
gator browse 10
```
