package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func run(ctx context.Context, args []string) error {

	fs := flag.NewFlagSet("simono", flag.ContinueOnError)
	var mode, appToken, botToken, signingSecretFlag string

	fs.StringVar(&mode, "mode", "http", "Mode - http or socket")
	fs.StringVar(&appToken, "app-token", "", "App token")
	fs.StringVar(&botToken, "bot-token", "", "Bot token")
	fs.StringVar(&signingSecretFlag, "signing-secret", "", "Signing secret, overrides SIMONO_SIGNING_SECRET env var")
	err := fs.Parse(args)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch mode {
	case "http":
		err = serveHttp(ctx, signingSecretFlag)
	case "socket":
		err = serveSocket(ctx, appToken, botToken)
	default:
		err = fmt.Errorf("unknown mode %v", mode)
	}
	return err
}

func main() {

	err := run(context.Background(), os.Args[1:])
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serveSocket(ctx context.Context, appToken string, botToken string) error {
	if appToken == "" || botToken == "" {
		return errors.New("both App token and Bot token need to be set")
	}
	return ServerSocket(ctx, appToken, botToken)
}

func serveHttp(ctx context.Context, signingSecretFlag string) error {
	signingSecret := os.Getenv("SIMONO_SIGNING_SECRET")
	if signingSecretFlag != "" {
		signingSecret = signingSecretFlag
	}

	if signingSecret == "" {
		return errors.New("signing secret needs to be filled in, either via command line flag signing-secret or SIMONO_SIGNING_SECRET env var")
	}

	return ServerHttp(ctx, signingSecret)
}
