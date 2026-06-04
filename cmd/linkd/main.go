// An http server that provides shorten and resolve link service over http
// (it also provides an endpoint for a health check)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/faizan2786/link"
	"github.com/faizan2786/link/internal/hlog"
	"github.com/faizan2786/link/internal/traceid"
	"github.com/faizan2786/link/rest"
)

type env struct {
	stdout   io.Writer
	stderr   io.Writer
	args     []string // command line arguments
	testMode bool
}

type config struct {
	addr        string        // http server address
	readTimeout time.Duration // server request reading timeout
	idleTimeout time.Duration // connection timeout for idle connections after the first request (because "keep-alive" connections are default in Go)
	lg          *slog.Logger  // a logger instance
}

func main() {

	// prepare the environment
	e := &env{
		stdout: os.Stdout,
		stderr: os.Stderr,
		args:   os.Args[1:],
	}

	// run the program
	if err := run(e); err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
}

func run(e *env) error {
	// instantiate a new structured text logger
	slg := slog.New(slog.NewTextHandler(e.stderr, nil)).With("app", "linkd")
	cfg := &config{lg: slg}

	if err := parseArgs(e.stdout, e.args, cfg); err != nil {
		return err
	}

	// start the server...
	slg.Info("starting an http server", "addr", cfg.addr, "read-timeout", cfg.readTimeout, "idle-timeout", cfg.idleTimeout)
	if e.testMode {
		return nil
	}

	err := runServer(context.Background(), cfg)
	if err != nil {
		slg.Error(err.Error()) // log the error
		return err
	}

	return nil
}

// helper function to parse command line args
func parseArgs(writer io.Writer, args []string, cfg *config) error {
	// define a new flagset to bind the command line args
	fs := flag.NewFlagSet("linkd", flag.ContinueOnError)
	fs.SetOutput(writer)
	fs.StringVar(&cfg.addr, "addr", "localhost:8080", "address to start the http server on")
	fs.DurationVar(&cfg.readTimeout, "timeout.read", 1*time.Second, "http server's read request timeout")
	fs.DurationVar(&cfg.idleTimeout, "timeout.idle", 5*time.Second, "http server's idle connection timeout")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: linkd [options]\n")
		fs.PrintDefaults()
	}

	// parse the arguments
	return fs.Parse(args)
}

func runServer(_ context.Context, cfg *config) error {

	// create a new logger with a trace log handler
	traceLogHandler := traceid.NewLogHandler(cfg.lg.Handler())
	lg := slog.New(traceLogHandler)

	// create a new shortener service instance
	sh := link.NewShortener(cfg.addr)

	// create a new http router (aka request multiplexer) and register handlers with corresponding url paths
	mux := http.NewServeMux()

	// register the health-check handler for any GET request at the root address
	mux.HandleFunc("GET /", rest.HealthCheckHandler)

	// register POST request to shorten urls
	mux.Handle("POST /shorten", rest.ShortenHandler(lg, sh))

	// register GET request to resolve shortened URLs
	// (The {key} is called a wildcard - a variable that captures the value at that path in the request
	// The mux extracts the value from the path and makes it available via r.PathValue("wildcard_name") i.e. r.PathValue("key") in this case
	// For example, a request to /resolve/abc123 will set key="abc123")
	mux.Handle("GET /resolve/{key}", rest.ResolveHandler(lg, sh))

	// register PUT request to update destination links for existing key
	mux.Handle("PUT /update/{key}", rest.UpdateHandler(lg, sh))

	// get a logging middleware to log all incoming requests
	middleware := hlog.MiddlewareWithLogging(lg)

	// create a http server with required options and register our muxer as it's Handler
	server := &http.Server{
		Addr:        cfg.addr,
		Handler:     traceid.Middleware(middleware(mux)), // wrap the mux in our middleware
		ReadTimeout: cfg.readTimeout,
		IdleTimeout: cfg.idleTimeout,
	}

	// start a http server using the muxer
	err := server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server closed unexpectedly: %w", err)
	}
	return nil
}
