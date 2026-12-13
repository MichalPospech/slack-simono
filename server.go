package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func ServerSocket(ctx context.Context, appToken, botToken string) error {
	client := slack.New(botToken, slack.OptionRetry(3), slack.OptionAppLevelToken(appToken), slack.OptionDebug(true))
	socketClient := socketmode.New(client)
	go func() {
		for {
			select {
			case event := <-socketClient.Events:
				processEvent(event, socketClient)
			case <-ctx.Done():
				return
			}
		}
	}()

	err := socketClient.RunContext(ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func processEvent(event socketmode.Event, socketClient *socketmode.Client) {
	switch event.Type {
	case socketmode.EventTypeSlashCommand:
		command, ok := event.Data.(slack.SlashCommand)
		if !ok {
			slog.Warn("Could not parse event", "event", event.Data)
			socketClient.Ack(*event.Request)
			return
		}
		// TODO fix context
		result := Handle(context.Background(), command)
		if result != nil {
			socketClient.Ack(*event.Request, result)
		} else {
			socketClient.Ack(*event.Request)
		}

	default:
		slog.Info("Event arrived", "type", event.Type)
	}
}

func ServerHttp(ctx context.Context, signingSecret string) error {
	var mux = http.NewServeMux()

	mux.HandleFunc("/commands", func(w http.ResponseWriter, r *http.Request) {
		var verifier, err = slack.NewSecretsVerifier(r.Header, signingSecret)
		if err != nil {
			slog.WarnContext(r.Context(), "could not create request verifier", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		r.Body = io.NopCloser(io.TeeReader(r.Body, &verifier))
		command, err := slack.SlashCommandParse(r)
		if err != nil {
			slog.WarnContext(r.Context(), "could not parse command", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if err = verifier.Ensure(); err != nil {
			slog.WarnContext(r.Context(), "could not verify caller", "error", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var msg = Handle(r.Context(), command)
		slog.InfoContext(r.Context(), "successfully processed command", "command", command.Command, "userId", command.UserID)
		if msg == nil {
			w.WriteHeader(http.StatusOK)
			return
		}
		var jsonBytes, jsonErr = json.Marshal(*msg)
		if jsonErr != nil {
			slog.ErrorContext(r.Context(), "could not serialize response", "error", jsonErr)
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
		cancelCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := server.Shutdown(cancelCtx)
		return err
	case err := <-errChan:
		return err
	}
}
