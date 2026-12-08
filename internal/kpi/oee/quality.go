package oee

import (
	"fmt"

	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type QualityResult struct {
	GoodParts  float64
	ScrapParts float64
	Quality    float64
}

type qualityState struct {
	goodParts  float64
	scrapParts float64

	startGoodParts     float64
	startScrapParts    float64
	hasStartGoodParts  bool // false, bis der erste Wert kam
	hasStartScrapParts bool
}

var q qualityState

func CalculateQuality(measurement model.Measurement) float64 {

	// Berechnung der Qualität: Gutteile / Gesamtteile (Gutteile-Schlechtteile)

	v, ok := measurement.Value.(float64)
	if !ok {
		fmt.Printf("TypeCastError: Wert != float64\n")
		return -1
	}

	switch measurement.Signal {
	case "ns=2;s=Presse_01.GoodParts":

		if !q.hasStartGoodParts {
			q.startGoodParts = v
			q.hasStartGoodParts = true
		}

		if v < q.goodParts {
			q.startGoodParts -= q.goodParts // Zähler zurückgesetzt
		}

		q.goodParts = v

	case "ns=2;s=Presse_01.ScrapParts":

		if !q.hasStartScrapParts {
			q.startScrapParts = v
			q.hasStartScrapParts = true
		}

		if v < q.scrapParts {
			q.startScrapParts -= q.scrapParts // Zähler zurückgesetzt
		}
		q.scrapParts = v

	}

	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts

	if good+scrap == 0 {
		return 0
	}

	return good / (good + scrap)
}

func EndShiftQuality() QualityResult {
	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts

	quality := 0.0
	if good+scrap > 0 {
		quality = good / (good + scrap)
	}

	q.startGoodParts = q.goodParts
	q.startScrapParts = q.scrapParts

	return QualityResult{
		GoodParts:  good,
		ScrapParts: scrap,
		Quality:    quality,
	}
}

func CurrentQuality() float64 {
	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts
	if good+scrap == 0 {
		return 0
	}

	return good / (good + scrap)
}
