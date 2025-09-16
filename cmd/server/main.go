package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"weather-api/internal/config"
	httpx "weather-api/internal/http"
	"weather-api/internal/http/middleware"
	"weather-api/internal/weather"
)

func main() {
	cfg := config.Load()

	client := &http.Client{Timeout: 12 * time.Second}
	w := weather.NewClient(client)

	r := chi.NewRouter()
	r.Use(middleware.RequestLogger)
	r.Use(middleware.CORS)

	h := httpx.NewHandlers(w)

	r.Get("/health", h.Health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/weather", func(r chi.Router) {
			r.Get("/current", h.GetCurrent)
			r.Get("/forecast", h.GetForecast)
		})
	})

	log.Printf("listening on :%d", cfg.Port)
	addr := ":" + cfg.PortString()
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
