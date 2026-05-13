package hbi

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Prediction struct {
	ValidAt    time.Time
	HBI        int
	Components map[string]float64
}

func getValue(line, key string) (string, error) {
	re := regexp.MustCompile(regexp.QuoteMeta(key) + ` = (\S+)`)
	m := re.FindStringSubmatch(line)
	if m == nil {
		return "", fmt.Errorf("could not find %q in %q", key, line)
	}
	return m[1], nil
}

func findPrediction(lines []string, forecastHour int, bearingFromDeg float64) (*Prediction, error) {
	target := fmt.Sprintf("STIM = %d", forecastHour)
	idx := -1
	for i, line := range lines {
		if strings.HasPrefix(line, target) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("could not find %q", target)
	}
	if idx-2 < 0 || idx+13 > len(lines) {
		return nil, fmt.Errorf("forecast hour %d slice out of bounds", forecastHour)
	}
	slice := lines[idx-2 : idx+13]

	rawTime, err := getValue(slice[0], "TIME")
	if err != nil {
		return nil, err
	}
	validAt, err := time.ParseInLocation("060102/1504", rawTime, time.UTC)
	if err != nil {
		return nil, fmt.Errorf("parsing TIME %q: %w", rawTime, err)
	}

	fields := strings.Fields(slice[11])
	if len(fields) < 8 {
		return nil, fmt.Errorf("sfc row %q: expected 8 fields, got %d", slice[11], len(fields))
	}
	tempC, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return nil, err
	}
	dewpointC, err := strconv.ParseFloat(fields[3], 64)
	if err != nil {
		return nil, err
	}
	windDir, err := strconv.ParseFloat(fields[5], 64)
	if err != nil {
		return nil, err
	}
	windSpeedKt, err := strconv.ParseFloat(fields[6], 64)
	if err != nil {
		return nil, err
	}

	cinsStr, err := getValue(slice[6], "CINS")
	if err != nil {
		return nil, err
	}
	cinh, err := strconv.ParseFloat(cinsStr, 64)
	if err != nil {
		return nil, err
	}

	hbi, comps := calculateHBI(tempC, dewpointC, windDir, windSpeedKt, cinh, bearingFromDeg)

	return &Prediction{
		ValidAt:    validAt,
		HBI:        hbi,
		Components: comps,
	}, nil
}

func relativeHumidity(tempC, dewpointC float64) float64 {
	return 100 * (math.Exp((17.625*dewpointC)/(243.04+dewpointC)) / math.Exp((17.625*tempC)/(243.04+tempC)))
}

func calculateHBI(tempC, dewpointC, windDir, windSpeedKt, cinh, bearingFrom float64) (int, map[string]float64) {
	rh := relativeHumidity(tempC, dewpointC)

	delta := math.Abs(windDir - bearingFrom)
	deltaAlt := math.Abs(360 - (windDir - bearingFrom))
	deltaDir := math.Min(delta, deltaAlt)
	deltaDirAdjusted := 90 - deltaDir

	cinhN := math.Min(squareNormal(cinh, 0, 500), 1.0)
	wind := squareNormal(10.0-windSpeedKt, 0, 10)
	windDirN := squareNormal(math.Abs(deltaDirAdjusted), 0, 90)
	temp := squareNormal(tempC, 14, 20)
	humidity := triangleNormal(rh, 0, 85, 100)

	windRaw := wind * windDirN * sign(deltaDirAdjusted) * 3

	raw := cinhN + windRaw + temp + humidity

	hbi := int(math.Round(clampF(raw, 0, 5)))

	return hbi, map[string]float64{
		"cinh":     cinhN,
		"wind":     windRaw,
		"temp":     temp,
		"humidity": humidity,
		"total":    raw,
	}
}
