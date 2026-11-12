package main

import (
	"log"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func ServerSocket(appToken, botToken string) {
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
