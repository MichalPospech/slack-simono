package main

import (
	"log"

	"github.com/slack-go/slack"
)

// Handle matches the slash command and dispatches goroutine on successful matching.
//
// nil is returned if the slash command is successfully matched and goroutine dispatched.
// In this case response is then sent via ResponseURL.
// slack.Msg is returned if the command could not be matched and contains help message.
// The returned message should be sent as a response.
func Handle(command slack.SlashCommand) *slack.Msg {
	switch command.Command {
	case "/simono":
		go handleSimono(command)
		return nil
	default:
		// safety net
		return &slack.Msg{
			Text:         "Unknown command, please call /simono",
			ResponseType: slack.ResponseTypeEphemeral,
		}
	}
}

func handleSimono(command slack.SlashCommand) {
	imageBlock := slack.ImageBlock{
		ImageURL: "https://pbs.twimg.com/media/FGZq8s_X0AUAthB.jpg",
		AltText:  "Simono, já už jsem úplně psychicky na dně, reálně už nemůžu dál...",
	}

	message := slack.WebhookMessage{
		Blocks: &slack.Blocks{
			BlockSet: []slack.Block{imageBlock},
		},
		ResponseType: slack.ResponseTypeInChannel,
	}

	err := slack.PostWebhook(command.ResponseURL, &message)
	if err != nil {
		log.Printf("Failed to send response, %v", err)
	}
}
