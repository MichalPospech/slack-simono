package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	var mode, appToken, botToken string

	flag.StringVar(&mode, "mode", "http", "Mode - http or socket")
	flag.StringVar(&appToken, "app-token", "", "App token")
	flag.StringVar(&botToken, "bot-token", "", "Bot token")
	flag.Parse()

	if appToken == "" || botToken == "" {
		log.Fatal("Both App token and Bot token need to be set")
		os.Exit(1)
	}
	switch mode {
	case "http":
		log.Fatal("HTTP mode is not supported yet")
		os.Exit(1)
	case "socket":
		go ServerSocket(appToken, botToken)
	default:
		log.Fatalf("Unknown mode %v.", mode)
		os.Exit(1)
	}

}
