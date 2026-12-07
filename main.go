package main

import (
	"context"
	"flag"
	"log"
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
	switch mode {
	case "http":
		signingSecret := os.Getenv("SIMONO_SIGNING_SECRET")
		if signingSecretFlag != "" {
			signingSecret = signingSecretFlag
		}

		if signingSecret == "" {
			log.Fatal("Signing secret needs to be filled in, either via command line flag signing-secret or SIMONO_SIGNING_SECRET env var")
		}

		ServerHttp(ctx, signingSecret)
	case "socket":
		if appToken == "" || botToken == "" {
			log.Fatal("Both App token and Bot token need to be set")
		}
		ServerSocket(ctx, appToken, botToken)
	default:
		log.Fatalf("Unknown mode %v.", mode)
	}

}
