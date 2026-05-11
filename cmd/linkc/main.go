package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/faizan2786/link"
	"github.com/faizan2786/link/rest"
)

type config struct {
	addr     string        // server address
	timeout  time.Duration // client timeout
	logLevel slog.Level    // (i.e. "info", "debug", "warning")
}

type params struct {
	command string // command to execute (i.e. "shorten" | "resolve" | "update" | "health")
	ln      link.Link
	key     link.Key
}

func main() {

	// create a context that can intercept terminate/kill commands
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	c := &config{logLevel: slog.LevelInfo}
	p := &params{}
	err := parseArgs(os.Args[1:], c, p)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, err.Error())
		}
		os.Exit(1)
	}

	// set the desired log level using handler options
	loggerOpts := &slog.HandlerOptions{Level: c.logLevel}
	slg := slog.New(slog.NewJSONHandler(os.Stderr, loggerOpts)).With("app", "linkc")

	// run the link client
	err = run(ctx, c, p)

	// check if a context was cancelled and return
	if ctx.Err() != nil {
		fmt.Fprintln(os.Stderr, ctx.Err().Error())
		os.Exit(1)
	}

	// log any other errors
	if err != nil {
		slg.Error(err.Error())
		os.Exit(1)
	}
}

func parseArgs(args []string, c *config, p *params) error {
	fs := flag.NewFlagSet("linkc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&c.addr, "addr", "http://localhost:8080", "linkd server's address")
	fs.DurationVar(&c.timeout, "timeout", 5*time.Second, "client's timeout")
	var level string
	fs.StringVar(&level, "log", "info", "set the level for the logger")

	fs.Usage = func() {
		// print custom message
		fmt.Fprintf(fs.Output(),
			"usage: %s [options] command <args>..."+
				"\ncommands:"+
				"\n\thealth"+
				"\n\tshorten <link> [key]"+
				"\n\tresolve <key>"+
				"\n\tupdate <key> <link>"+
				"\noptions:\n",
			fs.Name())

		// and then print default usage
		fs.PrintDefaults()
	}

	// parse the options and the arguments
	err := fs.Parse(args)
	if err != nil {
		return err
	}

	// parse the log level
	if err := c.logLevel.UnmarshalText([]byte(level)); err != nil {
		return fmt.Errorf("unknown log level: %q", level)
	}

	// get the command and its arguments
	nArgs := fs.NArg()
	if nArgs == 0 {
		return fmt.Errorf("no command given. need one command with its arguments")
	}

	p.command = fs.Arg(0) // first argument is the command

	// validate and parse the args for the command
	switch p.command {
	case "health":
		if nArgs > 1 {
			return fmt.Errorf("too many arguments for command: %v", p.command)
		}
	case "shorten":
		if nArgs < 2 {
			return fmt.Errorf("too few arguments for command: %v", p.command)
		}
		if nArgs > 3 {
			return fmt.Errorf("too many arguments for command: %v", p.command)
		}
		// get the url
		p.ln = link.Link{RawURL: fs.Arg(1)}
		// get the optional key
		if nArgs == 3 {
			p.ln.Key = link.Key(fs.Arg(2))
		}
		// validate
		if err := p.ln.Validate(c.addr); err != nil {
			return err
		}
	case "resolve":
		if nArgs != 2 {
			return fmt.Errorf("resolve requires exactly 1 argument, got %d", nArgs-1)
		}
		p.key = link.Key(fs.Arg(1))
		// validate
		if err := p.key.Validate(); err != nil {
			return err
		}
	case "update":
		if nArgs != 3 {
			return fmt.Errorf("update requires exactly 2 arguments, got %d", nArgs-1)
		}
		p.key = link.Key(fs.Arg(1))
		// validate
		if err := p.key.Validate(); err != nil {
			return err
		}
		p.ln = link.Link{RawURL: fs.Arg(2)}
		// validate
		if err := p.ln.Validate(c.addr); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown command: %v", p.command)
	}

	return nil
}

func run(ctx context.Context, c *config, p *params) error {
	opts := rest.ClientOptions{Timeout: c.timeout}
	client := rest.NewClient(c.addr, opts)
	var err error
	var ln link.Link
	var key link.Key
	switch p.command {
	case "health":
		if err = client.HealthCheck(ctx); err != nil {
			return err
		}
		fmt.Println("OK")

	case "shorten":
		if key, err = client.Shorten(ctx, p.ln); err != nil {
			return err
		}
		fmt.Printf("key = %s\n", key)

	case "resolve":
		if ln, err = client.Resolve(ctx, p.key); err != nil {
			return err
		}
		fmt.Printf("link = %s\n", ln.RawURL)

	case "update":
		if err = client.Update(ctx, p.key, p.ln); err != nil {
			return err
		}
		fmt.Println("link updated for key =", p.key)

	default:
		panic(fmt.Sprintf("unknown command: %s", p.command)) // should not happen
	}
	return nil
}
