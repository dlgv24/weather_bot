package main

import (
	"log"

	"github.com/dlgv24/weather_bot/clients/openweather"
	"github.com/dlgv24/weather_bot/internal/config"
	"github.com/dlgv24/weather_bot/internal/handlers"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		log.Fatal(err)
	}

	weatherClient := openweather.New(cfg.OpenWeatherKey)

	bot.Debug = cfg.Debug

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil || !update.Message.Chat.IsPrivate() {
			continue
		}

		reply := handlers.HandlerRouter(update.Message, weatherClient)
		if _, err := bot.Send(reply); err != nil {
			log.Println("Не удалось отправить сообщение")
		}
	}
}
