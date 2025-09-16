package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"weather-api/internal/weather"
)

type Handlers struct {
	Weather *weather.Client
}

func NewHandlers(w *weather.Client) *Handlers {
	return &Handlers{Weather: w}
}

func (h *Handlers) Health(wr http.ResponseWriter, r *http.Request) {
	writeJSON(wr, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) GetCurrent(w http.ResponseWriter, r *http.Request) {
	lat, lon, unit, err := parseCommonParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := h.Weather.GetCurrent(r.Context(), lat, lon, unit)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) GetForecast(w http.ResponseWriter, r *http.Request) {
	lat, lon, unit, err := parseCommonParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	days := 3
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 16 {
			days = n
		}
	}
	resp, err := h.Weather.GetForecast(r.Context(), lat, lon, days, unit)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func parseCommonParams(r *http.Request) (float64, float64, weather.Unit, error) {
	q := r.URL.Query()
	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		return 0, 0, "", errors.New("invalid lat")
	}
	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil {
		return 0, 0, "", errors.New("invalid lon")
	}
	unit := weather.UnitMetric
	if u := q.Get("unit"); u != "" {
		if u == string(weather.UnitImperial) {
			unit = weather.UnitImperial
		} else if u == string(weather.UnitMetric) {
			unit = weather.UnitMetric
		} else {
			return 0, 0, "", errors.New("unit must be metric or imperial")
		}
	}
	return lat, lon, unit, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
