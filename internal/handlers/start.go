package handlers

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func helloHandler(chatID int64) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(chatID, "👋 Привет! Я подскажу, какая погода ожидается рядом с тобой.\n\nНажми кнопку ниже, чтобы отправить геолокацию.")
	button := tgbotapi.NewKeyboardButtonLocation("📍 Отправить геолокацию")
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(tgbotapi.NewKeyboardButtonRow(button))
	return msg
}
