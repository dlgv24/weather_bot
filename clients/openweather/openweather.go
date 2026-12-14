package openweather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	key        string
	httpClient http.Client
}

func New(key string) *Client {
	return &Client{
		key:        key,
		httpClient: http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) Weather(lat, lon float64) (*WeatherResponse, error) {
	endpoint := "https://api.openweathermap.org/data/2.5/forecast?cnt=1&units=metric&lang=ru&lat=%f&lon=%f&appid=%s"
	resp, err := c.httpClient.Get(fmt.Sprintf(endpoint, lat, lon, c.key))
	if err != nil {
		return nil, fmt.Errorf("error getting weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error getting weather: %s", resp.Status)
	}

	var weatherResponse WeatherResponse
	err = json.NewDecoder(resp.Body).Decode(&weatherResponse)
	if err != nil {
		return nil, fmt.Errorf("error parsing weather response: %w", err)
	}
	return &weatherResponse, nil
}

func (c *Client) CityRU(city string) (string, error) {
	endpoint := "https://api.openweathermap.org/geo/1.0/direct?q=%s&limit=1&appid=%s"
	resp, err := c.httpClient.Get(fmt.Sprintf(endpoint, url.QueryEscape(city), c.key))
	if err != nil {
		return "", fmt.Errorf("error getting city ru: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error getting city ru: %s", resp.Status)
	}

	var cityResponses []CityResponse
	err = json.NewDecoder(resp.Body).Decode(&cityResponses)
	if err != nil {
		return "", fmt.Errorf("error parsing city ru: %w", err)
	}

	if len(cityResponses) != 1 {
		return "", fmt.Errorf("error parsing city ru: expected 1 response, got %d", len(cityResponses))
	}
	return cityResponses[0].LocalNames.Ru, nil
}
