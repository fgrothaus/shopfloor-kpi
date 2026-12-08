package co2

import (
	"log"

	"github.com/fgrothaus/shopfloor-kpi/internal/config"
	"github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type Co2Result struct {
	EnergyKWh float64
	Co2Kg     float64
	Factor    float64
}

type co2State struct {
	startCo2Measurement     float64
	startCo2MeasurementFlag bool
	currentCo2Measurement   float64
}

var initShiftMeasurement co2State

func Co2Footprint(measurement model.Measurement, cfg *config.Config) {

	value, ok := measurement.Value.(float64)

	if !ok {
		log.Printf("CO2: Wert ist kein float64: %v (%T)", measurement.Value, measurement.Value)
		return
	}

	if !initShiftMeasurement.startCo2MeasurementFlag {
		initShiftMeasurement.startCo2Measurement = value
		initShiftMeasurement.startCo2MeasurementFlag = true
	}

	if value < initShiftMeasurement.currentCo2Measurement {
		initShiftMeasurement.startCo2Measurement -= initShiftMeasurement.currentCo2Measurement
	}

	initShiftMeasurement.currentCo2Measurement = value
}

func EndCo2Footprint(cfg *config.Config) Co2Result {

	energy := initShiftMeasurement.currentCo2Measurement - initShiftMeasurement.startCo2Measurement
	co2_kg := energy * cfg.Kpis.Co2_emissionfactor

	initShiftMeasurement.startCo2Measurement = initShiftMeasurement.currentCo2Measurement

	return Co2Result{
		EnergyKWh: energy,
		Co2Kg:     co2_kg,
		Factor:    cfg.Kpis.Co2_emissionfactor,
	}

}
