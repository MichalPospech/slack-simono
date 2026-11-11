package main

import (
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
