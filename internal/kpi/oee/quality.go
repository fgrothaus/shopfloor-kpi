package oee

import (
	"fmt"

	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
)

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
		q.goodParts = v
		if !q.hasStartGoodParts {
			q.startGoodParts = v
			q.hasStartGoodParts = true
		}
	case "ns=2;s=Presse_01.ScrapParts":
		q.scrapParts = v
		if !q.hasStartScrapParts {
			q.startScrapParts = v
			q.hasStartScrapParts = true
		}
	}

	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts

	if good+scrap == 0 {
		return 0
	}

	return good / (good + scrap)
}

func EndShiftQuality() float64 {
	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts

	if good+scrap == 0 {
		return 0
	}

	quality := good / (good + scrap)
	q.startGoodParts = q.goodParts
	q.startScrapParts = q.scrapParts
	return quality
}

func CurrentQuality() float64 {
	good := q.goodParts - q.startGoodParts
	scrap := q.scrapParts - q.startScrapParts
	if good+scrap == 0 {
		return 0
	}
	return good / (good + scrap)
}
