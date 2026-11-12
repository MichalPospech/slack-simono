package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/slack-go/slack"
)

func TestHandle(t *testing.T) {
	t.Run("Handle simono, want nil", func(t *testing.T) {
		got := Handle(slack.SlashCommand{Command: "/simono"})
		if got != nil {
			t.Errorf("Expected nil, got (%v, %v)", got.Text, got.ResponseType)
		}
	})
	t.Run("Handle unknown, want slack.Msg", func(t *testing.T) {
		got := Handle(slack.SlashCommand{Command: "/unknown"})
		if got == nil {
			t.Fatalf("Expected slack.Msg, got nil")
		}
		if got.ResponseType != slack.ResponseTypeEphemeral {
			t.Errorf("Expected %v, got %v", slack.ResponseTypeEphemeral, got.ResponseType)
		}
	})
}

func TestHandleSimono(t *testing.T) {
	var gotMethod string
	var gotBody slack.WebhookMessage
	var gotParseError error

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotParseError = json.NewDecoder(r.Body).Decode(&gotBody)
	}))
	defer srv.Close()

	payload := slack.SlashCommand{ResponseURL: srv.URL}
	handleSimono(payload)

	if gotMethod != http.MethodPost {
		t.Errorf("Expected POST method, got %v", gotMethod)
	}
	if gotParseError != nil {
		t.Fatalf("Failed to parse body, got %v", gotParseError)
	}
	if gotBody.ResponseType != slack.ResponseTypeInChannel {
		t.Errorf("Expected %v got %v", slack.ResponseTypeInChannel, gotBody.ResponseType)
	}
	if gotBody.Blocks == nil {
		t.Fatalf("No blocks found on response")
	}
	if len(gotBody.Blocks.BlockSet) != 1 {
		t.Fatalf("Expected 1 block, got %v", len(gotBody.Blocks.BlockSet))
	}
	_, ok := gotBody.Blocks.BlockSet[0].(*slack.ImageBlock)
	if !ok {
		t.Fatalf("Expected image block, got %T", gotBody.Blocks.BlockSet[0])
	}

}
