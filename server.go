package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func ServerSocket(ctx context.Context, appToken, botToken string) {
	client := slack.New(botToken, slack.OptionRetry(3), slack.OptionAppLevelToken(appToken), slack.OptionDebug(true))
	socketClient := socketmode.New(client)
	go func() {
		for event := range socketClient.Events {
			switch event.Type {
			case socketmode.EventTypeSlashCommand:
				command, ok := event.Data.(slack.SlashCommand)
				if !ok {
					log.Printf("Could not parse event %v", event.Data)
					socketClient.Ack(*event.Request)
					continue
				}

				result := Handle(command)
				if result != nil {
					socketClient.Ack(*event.Request, result)
				} else {
					socketClient.Ack(*event.Request)
				}

			default:
				log.Printf("Event %v arrived", event.Type)
			}
		}
	}()
	_ = socketClient.Run()
}

func ServerHttp(ctx context.Context, signingSecret string) error {
	var mux = http.NewServeMux()

	mux.HandleFunc("/commands", func(w http.ResponseWriter, r *http.Request) {
		var verifier, err = slack.NewSecretsVerifier(r.Header, signingSecret)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		r.Body = io.NopCloser(io.TeeReader(r.Body, &verifier))
		command, err := slack.SlashCommandParse(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if err = verifier.Ensure(); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var msg = Handle(command)
		if msg == nil {
			w.WriteHeader(http.StatusOK)
			return
		}
		var jsonBytes, jsonErr = json.Marshal(*msg)
		if jsonErr != nil {
			http.Error(w, "Could not serialize response command.", http.StatusInternalServerError)
			return
		}
		// OK 200 with a body
		w.Header().Add("Content-Type", "application/json")
		w.Write(jsonBytes)

	})
	errChan := make(chan error, 1)
	var server = http.Server{Addr: ":8080", Handler: mux}
	go func() { errChan <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
		cancelCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		server.Shutdown(cancelCtx)
		return nil
	case err := <-errChan:
		return err
	}
}
