package oee

import (
	"fmt"
	"time"

	"github.com/fgrothaus/shopfloor-kpi/internal/config"
	"github.com/fgrothaus/shopfloor-kpi/internal/model"
)

type AvailabilityResponse struct {
	Runtime      time.Duration
	Plantime     time.Duration
	Availability float64
}

type availabilityState struct {
	initialTimestamp   time.Time
	timestampFlag      bool
	accumulatedRuntime time.Duration
}

var a availabilityState

func CalculateAvailability(measurement model.Measurement, cfg *config.Config, shiftStart time.Time) float64 {

	// Berechnung der Verfügbarkeit: Laufzeit (state.PRODUKTION = 2) / Geplante Produktionszeit (cfg.shift - cfg.break)

	v, ok := measurement.Value.(float64)
	if !ok {
		fmt.Printf("TypeCastError: Wert != float64\n")
		return -1
	}

	if v == 2 {
		if !a.timestampFlag {

			// Wenn start Before shiftStart, wurde der Collector nach dem KPI-Dienst gestartet
			start := measurement.Timestamp // Wert, den Collector als erstes schickt nach Neustart
			if start.Before(shiftStart) {
				// shiftStart ist der Wert, den KPI-main zum Programmstart gesetzt hat
				start = shiftStart // Phase begann vor der Schicht -> zählt erst ab Schichtbeginn
			}

			a.initialTimestamp = start // PRODUKTION startet
			a.timestampFlag = true
		}

	} else {
		if a.timestampFlag {
			runtimeDuration := measurement.Timestamp.Sub(a.initialTimestamp) // PRODUKTION endet
			a.accumulatedRuntime += runtimeDuration
			a.timestampFlag = false
		}
	}

	planned := plannedTime(time.Now(), shiftStart, cfg) // NENNER - Pausenzeiten abziehen.
	if planned <= 0 {
		return 0
	}

	return a.accumulatedRuntime.Seconds() / planned.Seconds()
}

func EndShiftAvailability(shiftEnd time.Time, cfg *config.Config, shiftStart time.Time) AvailabilityResponse {
	// Läuft gerade Produktion, gehört die Zeit bis zum Schichtende noch zur alten Schicht.
	// Die Phase läuft in der neuen Schicht weiter, beginnt dort aber beim Schichtwechsel.
	if a.timestampFlag {
		a.accumulatedRuntime += shiftEnd.Sub(a.initialTimestamp)
		a.initialTimestamp = shiftEnd
	}

	runtime := a.accumulatedRuntime
	planned := plannedTime(shiftEnd, shiftStart, cfg)

	result := 0.0
	if planned > 0 {
		result = runtime.Seconds() / planned.Seconds()
	}

	a.accumulatedRuntime = 0 // neue Schicht beginnt bei 0

	return AvailabilityResponse{
		Runtime:      runtime,
		Plantime:     planned,
		Availability: result,
	}
}

func plannedTime(now time.Time, shiftStart time.Time, cfg *config.Config) time.Duration {
	// Es wird bei der Laufzeit immer die verstrichene Zeit betrachtet.
	// Deswegen muss für die geplante Produktionszeit immer die verstrichene Zeit der Schicht betrachtet werden
	// und nicht die gesamte Schichtzeit.
	elapsed := now.Sub(shiftStart)                // Vergangene Zeit von jetzt - Schichtbeginn
	breakStart := cfg.Kpis.Shift_break_start      // Nach 10 Minuten fängt die Pause an
	breakEnd := breakStart + cfg.Kpis.Shift_break // Nach 12 Minuten ist Pause vorbei

	var breakDone time.Duration
	if elapsed >= breakEnd {
		breakDone = cfg.Kpis.Shift_break // Pause komplett vorbei
	} else if elapsed > breakStart {
		breakDone = elapsed - breakStart // mitten in der Pause
	}

	return elapsed - breakDone
}

// Für availability.go und performance.go
func currentRuntime(now time.Time) time.Duration {
	runtime := a.accumulatedRuntime
	if a.timestampFlag {
		runtime += now.Sub(a.initialTimestamp)
	}
	return runtime
}

func CurrentAvailability(now time.Time, cfg *config.Config, shiftStart time.Time) float64 {
	planned := plannedTime(now, shiftStart, cfg)
	if planned <= 0 {
		return 0
	}
	return currentRuntime(now).Seconds() / planned.Seconds()
}
