package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	h *http.Client
}

func NewClient(h *http.Client) *Client { return &Client{h: h} }

func (c *Client) GetCurrent(ctx context.Context, lat, lon float64, unit Unit) (*CurrentResponse, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%f", lat))
	params.Set("longitude", fmt.Sprintf("%f", lon))
	params.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,wind_speed_10m,wind_direction_10m")
	params.Set("timezone", "auto")

	if unit == UnitImperial {
		params.Set("temperature_unit", "fahrenheit")
		params.Set("wind_speed_unit", "mph")
		params.Set("precipitation_unit", "inch")
	} else {
		params.Set("temperature_unit", "celsius")
		params.Set("wind_speed_unit", "kmh")
		params.Set("precipitation_unit", "mm")
	}

	endpoint := "https://api.open-meteo.com/v1/forecast?" + params.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := c.h.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("open-meteo error: %s", resp.Status)
	}
	var raw struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  string  `json:"timezone"`
		Current struct {
			Temperature      float64 `json:"temperature_2m"`
			Humidity         float64 `json:"relative_humidity_2m"`
			FeelsLike        float64 `json:"apparent_temperature"`
			Precip           float64 `json:"precipitation"`
			WindSpeed        float64 `json:"wind_speed_10m"`
			WindDirection    float64 `json:"wind_direction_10m"`
		} `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	out := &CurrentResponse{
		Latitude:   raw.Latitude,
		Longitude:  raw.Longitude,
		Timezone:   raw.Timezone,
		Unit:       unit,
		Temperature: raw.Current.Temperature,
		FeelsLike:   raw.Current.FeelsLike,
		Humidity:    raw.Current.Humidity,
		Precip:      raw.Current.Precip,
		WindSpeed:   raw.Current.WindSpeed,
		WindDir:     raw.Current.WindDirection,
	}
	return out, nil
}

func (c *Client) GetForecast(ctx context.Context, lat, lon float64, days int, unit Unit) (*ForecastResponse, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%f", lat))
	params.Set("longitude", fmt.Sprintf("%f", lon))
	params.Set("daily", "temperature_2m_max,temperature_2m_min,precipitation_sum")
	params.Set("forecast_days", fmt.Sprintf("%d", days))
	params.Set("timezone", "auto")
	if unit == UnitImperial {
		params.Set("temperature_unit", "fahrenheit")
		params.Set("wind_speed_unit", "mph")
		params.Set("precipitation_unit", "inch")
	} else {
		params.Set("temperature_unit", "celsius")
		params.Set("wind_speed_unit", "kmh")
		params.Set("precipitation_unit", "mm")
	}

	endpoint := "https://api.open-meteo.com/v1/forecast?" + params.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := c.h.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("open-meteo error: %s", resp.Status)
	}
	var raw struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  string  `json:"timezone"`
		Daily struct {
			Time          []string  `json:"time"`
			TMax          []float64 `json:"temperature_2m_max"`
			TMin          []float64 `json:"temperature_2m_min"`
			PrecipSum     []float64 `json:"precipitation_sum"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	out := &ForecastResponse{
		Latitude:  raw.Latitude,
		Longitude: raw.Longitude,
		Timezone:  raw.Timezone,
		Unit:      unit,
		Days:      make([]ForecastDay, 0, len(raw.Daily.Time)),
	}
	for i := range raw.Daily.Time {
		out.Days = append(out.Days, ForecastDay{
			Date:      raw.Daily.Time[i],
			TMax:      raw.Daily.TMax[i],
			TMin:      raw.Daily.TMin[i],
			PrecipSum: raw.Daily.PrecipSum[i],
		})
	}
	return out, nil
}
