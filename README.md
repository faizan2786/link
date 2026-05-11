# link - URL Shortener Service

`link` is a URL shortener HTTP server written in Go. It allows you to shorten long URLs, resolve shortened links back to their original destinations, and track click statistics.

The project is based on the book **[Go by Example](https://www.manning.com/books/go-by-example)** by Inac Gumus.

## Features

- **URL Shortening**: Convert long URLs into short, 8-character keys.
- **Custom Keys**: Optionally specify custom keys for your shortened links.
- **Link Resolution**: Resolve shortened keys back to their original URLs.
- **Click Tracking**: Track the number of times each shortened link is visited.
- **Link Updates**: Update the destination URL for an existing shortened link.
- **Health Check**: Simple endpoint to verify server health.
- **Validation**: Prevents self-referential links and validates URLs.

## Usage

Start the server:

```bash
go run ./cmd/linkd/main.go [options]
```

### Options

- `-addr`: Address to start the HTTP server on (default: `localhost:8080`).
- `-timeout.read`: HTTP server's read request timeout (default: `1s`).
- `-timeout.idle`: HTTP server's idle connection timeout (default: `5s`).

**Example:**

Start the server on `localhost:8080`:

```bash
go run ./cmd/linkd/main.go -addr localhost:8080
```

### API Endpoints

**Health Check:**
```bash
GET /
```

**Shorten a URL:**
```bash
POST /shorten
```
Form data: `url` (required), `key` (optional)

**Resolve a shortened link:**
```bash
GET /resolve/{key}
```

**Update a shortened link:**
```bash
PUT /update/{key}
```
Form data: new `url` (required)

## Project Structure

### Package `link`

The core library containing the URL shortening logic.

**`link.go`**: Defines the `Link` and `Key` types with validation logic. Contains error types for handling various failure scenarios.

**`shorten.go`**: Implements the `Shortener` **service** with methods to `Shorten`, `Resolve`, and `Update` links. Manages in-memory storage and click tracking.

**`rest/handlers.go`**: HTTP request handlers for all API endpoints. Converts HTTP requests into the shortener service calls and handles error responses.

**`rest/client.go`**: HTTP client for programmatic access to the link service.

### CLI `cmd/linkd`

The HTTP server command-line interface for running the link service (uses `rest/handlers`).

- **`main.go`**: Handles command-line argument parsing, server configuration, and HTTP route registration.

### CLI `cmd/linkc`

A simple client CLI for interacting with the link service (uses `rest/client`).

- **`main.go`**: Command-line interface for shortening and resolving links.

## Testing

Run the test suite:

```bash
go test ./...
```

Benchmark tests:

```bash
go test -bench=. ./...
```
