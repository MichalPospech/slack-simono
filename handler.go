package main

import "github.com/slack-go/slack"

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

}
