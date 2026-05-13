package server

import (
	"fmt"
	"html/template"
	"math"
	"strings"
	"time"
)

func hbiDescription(hbi int) string {
	switch hbi {
	case 0:
		return "none"
	case 1:
		return "very low"
	case 2:
		return "low"
	case 3:
		return "moderate"
	case 4:
		return "high"
	case 5:
		return "extreme"
	default:
		return "N/A"
	}
}

func hbiSmallDate(t time.Time) string {
	tLocal := t.In(time.Local)
	now := time.Now()
	if tLocal.Year() == now.Year() && tLocal.YearDay() == now.YearDay() {
		return "Today"
	}
	return tLocal.Format("Mon, Jan 2")
}

func dateShort(t time.Time) string {
	return t.In(time.Local).Format("Jan 2")
}

func pct(value float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(value*100)))
}

func hbiBgTrmnlClass(hbi int) string {
	switch hbi {
	case 0:
		return "bg-gray-7"
	case 1:
		return "bg-gray-6"
	case 2:
		return "bg-gray-5"
	case 3:
		return "bg-gray-4"
	case 4:
		return "bg-gray-2"
	case 5:
		return "bg-black"
	default:
		return "bg-gray-7"
	}
}

func hbiTextTrmnlClass(hbi int) string {
	if hbi == 4 || hbi == 5 {
		return "text--white"
	}
	return ""
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"hbi_description":      hbiDescription,
		"hbi_small_date":       hbiSmallDate,
		"date_short":           dateShort,
		"pct":                  pct,
		"upcase":               strings.ToUpper,
		"hbi_bg_trmnl_class":   hbiBgTrmnlClass,
		"hbi_text_trmnl_class": hbiTextTrmnlClass,
	}
}
