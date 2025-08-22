# RSSHub

A CLI RSS feed aggregator that fetches, parses, and stores RSS feeds in PostgreSQL with background processing using a configurable worker pool.

## 🎯 Overview

RSSHub is a command-line application that helps you stay informed by collecting publications from various RSS sources in one centralized location. Perfect for journalists, researchers, analysts, and anyone who wants to track multiple news sources without visiting each website manually.

### Key Features

- 🔄 **Background RSS Processing**: Automatic feed fetching with configurable intervals
- ⚡ **Concurrent Worker Pool**: Parallel processing of multiple feeds
- 🗄️ **PostgreSQL Storage**: Persistent storage for feeds and articles
- 🐳 **Docker Support**: Easy deployment with Docker Compose
- 🎛️ **Dynamic Configuration**: Change intervals and worker count without restart
- 📝 **CLI Interface**: Simple command-line operations

## 🚀 Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- Make (optional)

### Installation

1. **Clone the repository**
   ```bash
   git clone <git@git.platform.alem.school:asarmukh/RSSHub.git>
   cd rsshub
   ```

2. **Build the application**
   ```bash
   go build -o rsshub ./cmd/rsshub/
   ```

3. **Start PostgreSQL with Docker Compose**
   ```bash
   docker-compose up 
   ```

### Basic Usage

1. **Add RSS feeds**
   ```bash
   ./rsshub add --name "tech-crunch" --url "https://techcrunch.com/feed/"
   ./rsshub add --name "hacker-news" --url "https://news.ycombinator.com/rss"
   ```

2. **Start background fetching** (in one terminal)
   ```bash
   ./rsshub fetch
   # Output: The background process for fetching feeds has started (interval = 3 minutes, workers = 3)
   ```

3. **Configure settings** (in another terminal)
   ```bash
   ./rsshub set-interval --duration 2m
   ./rsshub set-workers --count 5
   ```

4. **View articles**
   ```bash
   ./rsshub articles --feed-name "tech-crunch" --num 5
   ```

## 📋 Commands Reference

### Feed Management

| Command | Description | Example |
|---------|-------------|---------|
| `add` | Add new RSS feed | `./rsshub add --name "bbc" --url "https://feeds.bbci.co.uk/news/rss.xml"` |
| `list` | List all feeds | `./rsshub list --num 5` |
| `delete` | Remove feed | `./rsshub delete --name "tech-crunch"` |
| `articles` | Show articles from feed | `./rsshub articles --feed-name "bbc" --num 10` |

### Background Processing

| Command | Description | Example |
|---------|-------------|---------|
| `fetch` | Start background aggregation | `./rsshub fetch` |
| `set-interval` | Change fetch interval | `./rsshub set-interval --duration 5m` |
| `set-workers` | Resize worker pool | `./rsshub set-workers --count 8` |

### Utility

| Command | Description | Example |
|---------|-------------|---------|
| `--help` | Show help | `./rsshub --help` |

## ⚙️ Configuration

### Environment Variables

Create a `.env` file:

```env
# CLI App Settings
CLI_APP_TIMER_INTERVAL=3m
CLI_APP_WORKERS_COUNT=3

# PostgreSQL Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=changeme
POSTGRES_DBNAME=rsshub
```

### Docker Compose

The included `docker-compose.yml` sets up:

- **RSSHub**: Main CLI application
- **PostgreSQL**: Database (port 5432)

```bash
# Start all services
docker-compose up 

# Stop services
docker-compose down
```

## 🗄️ Database Schema

### Feeds Table
```sql
CREATE TABLE feeds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name TEXT UNIQUE NOT NULL,
    url TEXT NOT NULL
);
```

### Articles Table
```sql
CREATE TABLE articles (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title TEXT NOT NULL,
    link TEXT NOT NULL,
    published_at TIMESTAMP,
    description TEXT,
    feed_id UUID REFERENCES feeds(id)
);
```

## 🔄 RSS Feed Processing

The application processes RSS feeds with this structure:

```xml
<rss version="2.0">
  <channel>
    <title>Feed Title</title>
    <description>Feed Description</description>
    <item>
      <title>Article Title</title>
      <link>https://example.com/article</link>
      <description>Article summary</description>
      <pubDate>Mon, 06 Sep 2021 12:00:00 GMT</pubDate>
    </item>
  </channel>
</rss>
```

## 🧪 Example RSS Feeds

Try these feeds to get started:

- **TechCrunch**: `https://techcrunch.com/feed/`
- **Hacker News**: `https://news.ycombinator.com/rss`
- **BBC World**: `https://feeds.bbci.co.uk/news/world/rss.xml`
- **The Verge**: `https://www.theverge.com/rss/index.xml`
- **Ars Technica**: `http://feeds.arstechnica.com/arstechnica/index`

## 🔧 Development

### Building

```bash
# Standard build
go build -o rsshub ./cmd/rsshub/

# Build with race detection
go build -race -o rsshub ./cmd/rsshub/

# Run with race detection
go run -race ./cmd/rsshub/main.go 
```

### Code Quality

- Code must be formatted with [gofumpt](https://github.com/mvdan/gofumpt)
- No race conditions (test with `-race` flag)
- Graceful shutdown handling
- Proper error handling and logging

## 📊 Performance

### Defaults
- **Fetch Interval**: 3 minutes
- **Workers**: 3 concurrent
- **Request Timeout**: 30 seconds

### Scaling Recommendations
- **Small setup**: 3-5 workers, 2-3 minute intervals
- **Medium setup**: 5-10 workers, 1-2 minute intervals  
- **Large setup**: 10+ workers, 30 second intervals

Monitor your system resources and RSS server response times when scaling.
