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

func main() {
	var mode, appToken, botToken, signingSecretFlag string

	flag.StringVar(&mode, "mode", "http", "Mode - http or socket")
	flag.StringVar(&appToken, "app-token", "", "App token")
	flag.StringVar(&botToken, "bot-token", "", "Bot token")
	flag.StringVar(&signingSecretFlag, "signing-secret", "", "Signing secret, overrides SIMONO_SIGNING_SECRET env var")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var err error
	switch mode {
	case "http":
		err = serveHttp(ctx, signingSecretFlag)
	case "socket":
		err = serveSocket(ctx, appToken, botToken)
	default:
		err = fmt.Errorf("unknown mode %v", mode)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		stop()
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
