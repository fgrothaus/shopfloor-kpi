package oee

import (
	"fmt"
	"time"

	"github.com/fgrothaus/shopfloor-kpi/internal/config"
	"github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type availabilityState struct {
	shiftStart         time.Time
	initialTimestamp   time.Time
	timestampFlag      bool
	accumulatedRuntime time.Duration
}

var a = availabilityState{shiftStart: time.Now()}

func CalculateAvailability(measurement model.Measurement, cfg *config.Config) float64 {

	// Berechnung der Verfügbarkeit: Laufzeit (state.PRODUKTION = 2) / Geplante Produktionszeit (cfg.shift - cfg.break)

	v, ok := measurement.Value.(float64)
	if !ok {
		fmt.Printf("TypeCastError: Wert != float64\n")
		return -1
	}

	if v == 2 {
		if !a.timestampFlag {
			a.initialTimestamp = measurement.Timestamp // PRODUKTION startet
			a.timestampFlag = true
		}

	} else {
		if a.timestampFlag {
			runtimeDuration := measurement.Timestamp.Sub(a.initialTimestamp) // PRODUKTION endet
			a.accumulatedRuntime += runtimeDuration
			a.timestampFlag = false
		}
	}

	now := time.Now()

	// Wenn mitten im State PRODUKTION die Schicht zuende ist, wird die aktuell verstrichene Zeit von dem aktuellen PRODUKTION-Block zur aktuellen Zeit addiert.
	// Ansonsten würde die Zeit von PRODUKTION zu 100% der neuen Schicht zugeschrieben werden, was falsch ist.
	runtime := a.accumulatedRuntime
	if a.timestampFlag {
		runtime += now.Sub(a.initialTimestamp) // ZÄHLER
	}

	// Es werden bei der Laufzeit immer die verstrichene Zeit betrachtet.
	// Deswegen muss für die geplante Produktionszeit immer die verstrichene Zeit der Schicht betrachtet werden
	// und nicht die gesamte Schichtzeit.
	elapsed := now.Sub(a.shiftStart)              // Vergangene Zeit von jetzt - Schichtbeginn
	breakStart := cfg.Kpis.Shift_break_start      // Nach 10 Minuten fängt die Pause an
	breakEnd := breakStart + cfg.Kpis.Shift_break // Nach 12 Minuten ist Pause vorbei

	var breakDone time.Duration // Automatischer 0 Wert durch Go-Compiler

	if elapsed >= breakEnd {
		breakDone = cfg.Kpis.Shift_break // 2 Minuten
	} else if elapsed > breakStart {
		breakDone = elapsed - breakStart // 0:00-1:59 Minuten
	}

	planned := elapsed - breakDone // NENNER - Pausenzeiten abziehen.
	if planned <= 0 {
		return 0
	}

	return runtime.Seconds() / planned.Seconds()
}
