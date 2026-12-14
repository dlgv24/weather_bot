package openweather

type WeatherResponse struct {
	City struct {
		Name     string `json:"name"`
		Timezone int    `json:"timezone"`
	} `json:"city"`
	List []struct {
		Dt                       int64   `json:"dt"`
		PrecipitationProbability float64 `json:"pop"`
		Main                     struct {
			Temp      float64 `json:"temp"`
			FeelsLike float64 `json:"feels_like"`
			Humidity  int     `json:"humidity"`
		} `json:"main"`
		Wind struct {
			Speed float64 `json:"speed"`
		} `json:"wind"`
		Weather []struct {
			Description string `json:"description"`
		} `json:"weather"`
	} `json:"list"`
}

type CityResponse struct {
	LocalNames struct {
		Ru string `json:"ru"`
	} `json:"local_names"`
}
