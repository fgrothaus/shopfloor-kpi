package oee

import (
	"fmt"

	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type initQuality struct {
	startGoodParts  float64
	startScrapParts float64
}

var goodParts float64
var scrapParts float64

var startGoodParts float64
var startScrapParts float64
var hasStartGoodParts bool // false, bis der erste Wert kam
var hasStartScrapParts bool

func CalculateQuality(part model.Measurement) float64 {

	v, ok := part.Value.(float64)
	if !ok {
		fmt.Printf("TypeCastError: Wert != float64\n")
		return -1
	}

	switch part.Signal {
	case "ns=2;s=Presse_01.GoodParts":
		goodParts = v
		if !hasStartGoodParts {
			startGoodParts = v
			hasStartGoodParts = true
		}
	case "ns=2;s=Presse_01.ScrapParts":
		scrapParts = v
		if !hasStartScrapParts {
			startScrapParts = v
			hasStartScrapParts = true
		}
	}

	good := goodParts - startGoodParts
	scrap := scrapParts - startScrapParts

	if good+scrap == 0 {
		return 0
	}

	return goodParts / (goodParts + scrapParts)
}
