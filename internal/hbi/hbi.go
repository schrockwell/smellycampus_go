// Package hbi computes the Horse Barn Index from BUFKIT GFS soundings.
package hbi

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	DefaultSite = "ijd"

	cacheTTL    = 6 * time.Hour
	bearingFrom = 20.0
)

var forecastHours = []int{6, 30, 54, 78, 102, 126, 150, 174}

type bufkitCache struct {
	mu    sync.Mutex
	site  string
	text  string
	stamp time.Time
}

var cache = &bufkitCache{}

func fetchBufkitData(site string) (string, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	if cache.site == site && cache.text != "" && time.Since(cache.stamp) < cacheTTL {
		return cache.text, nil
	}

	url := fmt.Sprintf("http://www.meteo.psu.edu/bufkit/data/GFS/12/gfs3_%s.buf", site)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bufkit fetch: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	cache.site = site
	cache.text = string(body)
	cache.stamp = time.Now()
	return cache.text, nil
}

type Forecast struct {
	Time       time.Time
	HBI        int
	Components map[string]float64
}

type ForecastData struct {
	Today     Forecast
	HasToday  bool
	Forecasts []Forecast
	Now       time.Time
}

func FetchForecasts(site string) (*ForecastData, error) {
	text, err := fetchBufkitData(site)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(text, "\r\n")

	now := time.Now()
	todayLocal := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	var forecasts []Forecast
	for _, hour := range forecastHours {
		pred, err := findPrediction(lines, hour, bearingFrom)
		if err != nil {
			return nil, err
		}
		predLocal := pred.ValidAt.In(time.Local)
		predDate := time.Date(predLocal.Year(), predLocal.Month(), predLocal.Day(), 0, 0, 0, 0, time.Local)
		if predDate.Before(todayLocal) {
			continue
		}
		forecasts = append(forecasts, Forecast{
			Time:       pred.ValidAt,
			HBI:        pred.HBI,
			Components: pred.Components,
		})
	}

	data := &ForecastData{
		Forecasts: forecasts,
		Now:       now,
	}
	if len(forecasts) > 0 {
		data.Today = forecasts[0]
		data.HasToday = true
	}
	return data, nil
}
