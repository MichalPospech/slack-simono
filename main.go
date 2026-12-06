package main

import (
	"flag"
	"log"
)

func main() {
	var mode, appToken, botToken, signingSecret string

	flag.StringVar(&mode, "mode", "http", "Mode - http or socket")
	flag.StringVar(&appToken, "app-token", "", "App token")
	flag.StringVar(&botToken, "bot-token", "", "Bot token")
	flag.StringVar(&signingSecret, "signing-secret", "", "Signing secret")
	flag.Parse()

	switch mode {
	case "http":
		if signingSecret == "" {
			log.Fatal("Signing secret needs to be filled in")
		}
		ServerHttp(signingSecret)
	case "socket":
		if appToken == "" || botToken == "" {
			log.Fatal("Both App token and Bot token need to be set")
		}
		ServerSocket(appToken, botToken)
	default:
		log.Fatalf("Unknown mode %v.", mode)
	}

}
