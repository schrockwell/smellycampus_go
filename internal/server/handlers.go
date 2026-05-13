package server

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"smellycampus/internal/hbi"
)

type apiForecast struct {
	HBI         int                `json:"hbi"`
	Description string             `json:"description"`
	Date        string             `json:"date"`
	Time        string             `json:"time"`
	BgClass     string             `json:"bg_class"`
	TextClass   string             `json:"text_class"`
	Components  map[string]float64 `json:"components"`
}

type apiResponse struct {
	Today     *apiForecast  `json:"today"`
	Forecasts []apiForecast `json:"forecasts"`
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := hbi.FetchForecasts(s.site)
	if err != nil {
		log.Printf("forecast error: %v", err)
		http.Error(w, "forecast unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.Execute(w, data); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	data, err := hbi.FetchForecasts(s.site)
	if err != nil {
		log.Printf("forecast error: %v", err)
		http.Error(w, "forecast unavailable", http.StatusBadGateway)
		return
	}

	forecasts := make([]apiForecast, 0, len(data.Forecasts))
	for _, f := range data.Forecasts {
		forecasts = append(forecasts, apiForecast{
			HBI:         f.HBI,
			Description: hbiDescription(f.HBI),
			Date:        hbiSmallDate(f.Time),
			Time:        f.Time.UTC().Format(time.RFC3339),
			BgClass:     hbiBgTrmnlClass(f.HBI),
			TextClass:   hbiTextTrmnlClass(f.HBI),
			Components:  f.Components,
		})
	}

	resp := apiResponse{Forecasts: forecasts}
	if len(forecasts) > 0 {
		resp.Today = &forecasts[0]
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func (s *Server) handleUp(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("ok"))
}
