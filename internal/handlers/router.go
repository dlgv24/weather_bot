package handlers

import (
	"github.com/dlgv24/weather_bot/clients/openweather"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func HandlerRouter(msg *tgbotapi.Message, client *openweather.Client) tgbotapi.MessageConfig {
	if msg.Location != nil {
		return weatherHandler(msg, client)
	}

	return helloHandler(msg.Chat.ID)
}
