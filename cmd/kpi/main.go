package main

import (
	"encoding/json"
	"flag"
	"log"
	"time"

	config "github.com/fgrothaus/shopfloor-kpi/internal/config"
	co2 "github.com/fgrothaus/shopfloor-kpi/internal/kpi/co2"
	oee "github.com/fgrothaus/shopfloor-kpi/internal/kpi/oee"
	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
	mqtt_broker "github.com/fgrothaus/shopfloor-kpi/internal/mqtt"
)

// main ist die Main-Goroutine und blockiert den Prozess, wenn der messageChannel leer ist.
func main() {
	cfg, err := config.LoadConfig("../../configs/config.toml")
	if err != nil {
		log.Fatalf("Konfiguration: %v", err)
	}

	log.Printf("Config: %+v", cfg.Kpis)
	if cfg.Kpis.Shift_duration <= 0 {
		log.Fatalf("shift_duration fehlt oder ist 0 in der Config")
	}

	if cfg.Kpis.Intermediate_timer_duration <= 0 {
		log.Fatalf("intermediate_timer_duration fehlt oder ist 0 in der Config")
	}

	shiftStart := time.Now() // Markiert den zentralen Schichtstart für OEE-Berechnung

	topic := flag.String("topic", "presse_01/#", "The topic name to/from which to publish/subscribe")
	broker := flag.String("broker", "tcp://localhost:1883", "The broker URI. ex: tcp://10.10.1.1:1883")
	id := flag.String("id", "shopfloor-kpi", "The ClientID (optional)")
	qos := flag.Int("qos", 0, "The Quality of Service 0,1,2 (default 0)")
	flag.Parse()

	client, messageChannel := mqtt_broker.SubConnect(broker, id)
	defer client.Disconnect(250)

	if err := mqtt_broker.Subscribe(client, topic, byte(*qos)); err != nil {
		log.Fatalf("subscribe: %v", err)
	}

	shiftTimer := time.NewTimer(cfg.Kpis.Shift_duration)
	intermediateTicker := time.NewTicker(cfg.Kpis.Intermediate_timer_duration)
	defer intermediateTicker.Stop()

	for {
		select {
		case msg := <-messageChannel:
			var m model.Measurement
			if err := json.Unmarshal([]byte(msg[1]), &m); err != nil {
				log.Printf("ungültige Nachricht: %v", err)
				continue
			}

			switch m.Signal {
			case "ns=2;s=Presse_01.GoodParts", "ns=2;s=Presse_01.ScrapParts":
				quality := oee.CalculateQuality(m)
				// log.Printf("Received message on topic %s: %s", msg[0], msg[1])
				// log.Printf("QUALITÄT: %v", quality)
				_ = quality
			case "ns=2;s=Presse_01.StrokeCounter":
				performance := oee.CalculatePerformance(m, cfg)
				// log.Printf("Received message on topic %s: %s", msg[0], msg[1])
				// log.Printf("LEISTUNG: %v", performance)
				_ = performance
			case "ns=2;s=Presse_01.State":
				// Die Verfügbarkeit wird mit jedem Statuswechsel zwischenberechnet. Sprich es wird produziert, oder nicht, deswegen ist der Wert immer genau.
				availability := oee.CalculateAvailability(m, cfg, shiftStart)
				// log.Printf("Received message on topic %s: %s", msg[0], msg[1])
				// log.Printf("VERFÜGBARKEIT: %v", availability)
				_ = availability
			case "ns=2;s=Presse_01.EnergyTotal":
				co2.Co2Footprint(m, cfg)
			}
		case now := <-intermediateTicker.C:
			quality := oee.CurrentQuality()
			performance := oee.CurrentPerformance(now, cfg)
			availability := oee.CurrentAvailability(now, cfg, shiftStart)
			log.Printf("--- Live: Qualität %.1f %% | Leistung %.1f %% | Verfügbarkeit %.1f %% | OEE %.1f %% ---",
				quality*100, performance*100, availability*100,
				quality*performance*availability*100)

		case now := <-shiftTimer.C:
			// Nach der Schicht wird jeweils der Schlusswert berechnet
			quality := oee.EndShiftQuality()
			log.Printf("=== Schichtende: Qualität %.1f %% ===", quality*100)
			performance := oee.EndShiftPerformance(now, cfg)
			log.Printf("=== Schichtende: Leistung %.1f %% ===", performance*100)
			availability := oee.EndShiftAvailability(now, cfg, shiftStart)
			log.Printf("=== Schichtende: Verfügbarkeit %.1f %% ===", availability*100)
			oee_ := quality * performance * availability
			log.Printf("=== Schichtende: OEE %.1f %% ===", oee_*100)
			co2Footprint := co2.EndCo2Footprint(cfg)
			log.Printf("=== Schichtende: CO2 %.3f kg ===", co2Footprint)

			shiftStart = now                          // neue Schicht beginnt jetzt
			shiftTimer.Reset(cfg.Kpis.Shift_duration) // Timer für die nächste Schicht
		}
	}

}
