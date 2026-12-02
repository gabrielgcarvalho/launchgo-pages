package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd, args := os.Args[1], os.Args[2:]

	var err error
	switch cmd {
	case "api":
		err = runAPI(ctx, args)
	case "worker":
		err = runWorker(ctx, args)
	case "serve":
		err = runServe(ctx, args)
	case "deploy":
		err = runDeploy(ctx, args)
	case "-h", "--help", "help":
		usage(os.Stdout)
		return
	default:
		fmt.Fprintf(os.Stderr, "launchgo: unknown command %q\n\n", cmd)
		usage(os.Stderr)
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "launchgo %s: %v\n", cmd, err)
		os.Exit(1)
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `launchgo — static site host

Usage:
  launchgo <command> [flags]

Commands:
  api      HTTP API (auth, projects, webhooks, dashboard)
  worker   Deploy job runner
  serve    Serve user sites
  deploy   Upload a local folder as a deployment (dev tool)

Run "launchgo <command> -h" for command flags.
`)
}

func runAPI(ctx context.Context, args []string) error {
	return fmt.Errorf("not implemented yet")
}

func runWorker(ctx context.Context, args []string) error {
	return fmt.Errorf("not implemented yet")
}

func runServe(ctx context.Context, args []string) error {
	return fmt.Errorf("not implemented yet")
}
