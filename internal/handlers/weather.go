package handlers

import (
	"fmt"
	"html"
	"time"

	"github.com/dlgv24/weather_bot/clients/openweather"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func weatherHandler(msg *tgbotapi.Message, client *openweather.Client) tgbotapi.MessageConfig {
	weather, err := client.Weather(msg.Location.Latitude, msg.Location.Longitude)
	if err != nil || len(weather.List) == 0 || len(weather.List[0].Weather) == 0 {
		return tgbotapi.NewMessage(msg.Chat.ID, "Не удалось получить прогноз. Попробуй отправить геолокацию ещё раз.")
	}

	city := weather.City.Name
	if city == "" {
		city = "Твоя геолокация"
	} else if name, err := client.CityRU(city); err == nil && name != "" {
		city = name
	}

	forecast := weather.List[0]
	zone := time.FixedZone("", weather.City.Timezone)
	forecastTime := time.Unix(forecast.Dt, 0).In(zone)

	text := fmt.Sprintf(`📍 <b>%s</b>
<b>Прогноз на %s</b>

🌡 <b>%.1f °C</b>, %s
Ощущается как %.1f °C

💨 Ветер %.1f м/с
💧 Влажность %d%%
☔ Вероятность осадков %.0f%%`,
		html.EscapeString(city), forecastTime.Format("02.01 в 15:04"),
		forecast.Main.Temp, html.EscapeString(forecast.Weather[0].Description),
		forecast.Main.FeelsLike, forecast.Wind.Speed, forecast.Main.Humidity,
		forecast.PrecipitationProbability*100)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeHTML
	return reply
}
