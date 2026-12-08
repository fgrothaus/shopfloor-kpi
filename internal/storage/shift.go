package storage

import "time"

type ShiftRecord struct {
	Machine    string
	ShiftStart time.Time
	ShiftEnd   time.Time

	PlannedTimeS  float64
	RuntimeS      float64
	ActualStrokes float64
	TargetStrokes float64
	GoodParts     float64
	ScrapParts    float64
	EnergyKWh     float64
	Co2Kg         float64
	Co2Factor     float64

	Availability float64
	Performance  float64
	Quality      float64
	OEE          float64
}
