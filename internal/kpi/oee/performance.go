package oee

import (
	"fmt"
	"time"

	"github.com/fgrothaus/shopfloor-kpi/internal/config"
	"github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type PerformanceResponse struct {
	ActualStrokes float64
	TargetStrokes float64
	Performance   float64
}

type performanceState struct {
	strokeStart     float64
	strokeStartFlag bool
	strokeCurrent   float64
}

var p performanceState

func CalculatePerformance(measurement model.Measurement, cfg *config.Config) float64 {

	// Berechnung der Leistung: [StrokeCounter (Ende) - StrokeCounter (Start)] / [Laufzeit (state.PRODUKTION = 2) / cfg.TargetCycleTime]
	v, ok := measurement.Value.(float64)
	if !ok {
		fmt.Printf("TypeCastError: Wert != float64\n")
		return -1
	}

	if !p.strokeStartFlag {
		p.strokeStart = v
		p.strokeStartFlag = true
	}

	if v < p.strokeCurrent {
		p.strokeStart -= p.strokeCurrent
	}

	p.strokeCurrent = v

	actualStrokes := v - p.strokeStart

	runtime := currentRuntime(measurement.Timestamp)
	targetStrokes := runtime.Seconds() / cfg.Kpis.Target_cycle_time.Seconds()

	if targetStrokes == 0 {
		return 0
	}

	return actualStrokes / targetStrokes
}

func EndShiftPerformance(shiftEnd time.Time, cfg *config.Config) PerformanceResponse {
	actualStrokes := p.strokeCurrent - p.strokeStart

	runtime := currentRuntime(shiftEnd)
	targetStrokes := runtime.Seconds() / cfg.Kpis.Target_cycle_time.Seconds()

	performance := 0.0
	if targetStrokes > 0 {
		performance = actualStrokes / targetStrokes
	}

	p.strokeStart = p.strokeCurrent // neue Schicht beginnt beim aktuellen Zählerstand

	return PerformanceResponse{
		ActualStrokes: actualStrokes,
		TargetStrokes: targetStrokes,
		Performance:   performance,
	}
}

func CurrentPerformance(now time.Time, cfg *config.Config) float64 {
	actualStrokes := p.strokeCurrent - p.strokeStart
	targetStrokes := currentRuntime(now).Seconds() / cfg.Kpis.Target_cycle_time.Seconds()
	if targetStrokes == 0 {
		return 0
	}
	return actualStrokes / targetStrokes
}
