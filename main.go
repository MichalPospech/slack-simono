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

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/exporters/autoexport"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func run(ctx context.Context, args []string) (err error) {

	fs := flag.NewFlagSet("simono", flag.ContinueOnError)
	var mode, appToken, botToken, signingSecretFlag string

	fs.StringVar(&mode, "mode", "http", "Mode - http or socket")
	fs.StringVar(&appToken, "app-token", "", "App token")
	fs.StringVar(&botToken, "bot-token", "", "Bot token")
	fs.StringVar(&signingSecretFlag, "signing-secret", "", "Signing secret, overrides SIMONO_SIGNING_SECRET env var")
	err = fs.Parse(args)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownLogging, err := setupLogging(ctx)
	if err != nil {
		return err
	}

	defer func() {
		timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		logErr := shutdownLogging(timeoutCtx)
		err = errors.Join(err, logErr)
		cancel()
	}()

	switch mode {
	case "http":
		err = serveHttp(ctx, signingSecretFlag)
	case "socket":
		err = serveSocket(ctx, appToken, botToken)
	default:
		err = fmt.Errorf("unknown mode %v", mode)
	}

	if err != nil {
		slog.ErrorContext(ctx, "An error occurred, shutting down.", "error", err, "mode", mode)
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

func setupLogging(ctx context.Context) (func(context.Context) error, error) {
	exporter, err := autoexport.NewLogExporter(ctx)
	if err != nil {
		return nil, err
	}
	processor := sdklog.NewBatchProcessor(exporter)
	loggerProvider := sdklog.NewLoggerProvider(sdklog.WithProcessor(processor))
	logHandler := otelslog.NewHandler("slack-simono", otelslog.WithLoggerProvider(loggerProvider))
	slog.SetDefault(slog.New(logHandler))
	return loggerProvider.Shutdown, nil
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
