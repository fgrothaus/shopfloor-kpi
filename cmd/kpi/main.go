package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"time"

	config "github.com/fgrothaus/shopfloor-kpi/internal/config"
	co2 "github.com/fgrothaus/shopfloor-kpi/internal/kpi/co2"
	oee "github.com/fgrothaus/shopfloor-kpi/internal/kpi/oee"
	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
	mqtt_broker "github.com/fgrothaus/shopfloor-kpi/internal/mqtt"
	storage "github.com/fgrothaus/shopfloor-kpi/internal/storage"
)

// main ist die Main-Goroutine und blockiert den Prozess, wenn der messageChannel leer ist.
func main() {

	configPath := flag.String("config", "../../configs/config.toml", "Pfad zur Config-Datei")
	topic := flag.String("topic", "presse_01/#", "The topic name to/from which to publish/subscribe")
	broker := flag.String("broker", "tcp://localhost:1883", "The broker URI. ex: tcp://10.10.1.1:1883")
	id := flag.String("id", "shopfloor-kpi", "The ClientID (optional)")
	qos := flag.Int("qos", 0, "The Quality of Service 0,1,2 (default 0)")
	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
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

	pool, err := storage.Connect(context.Background(), cfg.Database.Url)
	if err != nil {
		log.Fatalf("DB Fehler: %v", err)
	}
	defer pool.Close()

	shiftStart := time.Now() // Markiert den zentralen Schichtstart für OEE-Berechnung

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
			oeeLive := quality * performance * availability
			log.Printf("--- Live: Qualität %.1f %% | Leistung %.1f %% | Verfügbarkeit %.1f %% | OEE %.1f %% ---",
				quality*100, performance*100, availability*100,
				quality*performance*availability*100)

			liveRecord := storage.LiveRecord{
				Time:         now,
				Machine:      cfg.Kpis.Machine,
				Availability: availability,
				Performance:  performance,
				Quality:      quality,
				OEE:          oeeLive,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := storage.InsertLive(ctx, pool, liveRecord); err != nil {
				log.Printf("Live-Wert speichern fehlgeschlagen: %v", err)
			}
			cancel()

		case now := <-shiftTimer.C:
			// Nach der Schicht wird jeweils der Schlusswert berechnet
			qualityRes := oee.EndShiftQuality()
			log.Printf("=== Schichtende: Qualität %.1f %% ===", qualityRes.Quality*100)
			performanceRes := oee.EndShiftPerformance(now, cfg)
			log.Printf("=== Schichtende: Leistung %.1f %% ===", performanceRes.Performance*100)
			availabilityRes := oee.EndShiftAvailability(now, cfg, shiftStart)
			log.Printf("=== Schichtende: Verfügbarkeit %.1f %% ===", availabilityRes.Availability*100)
			oee_ := qualityRes.Quality * performanceRes.Performance * availabilityRes.Availability
			log.Printf("=== Schichtende: OEE %.1f %% ===", oee_*100)
			co2Footprint := co2.EndCo2Footprint(cfg)
			log.Printf("=== Schichtende: CO2 %.3f kg ===", co2Footprint.Co2Kg)

			record := storage.ShiftRecord{
				Machine:    cfg.Kpis.Machine,
				ShiftStart: shiftStart, // Beginn der Schicht, die gerade endet
				ShiftEnd:   now,

				PlannedTimeS:  availabilityRes.Plantime.Seconds(),
				RuntimeS:      availabilityRes.Runtime.Seconds(),
				ActualStrokes: performanceRes.ActualStrokes,
				TargetStrokes: performanceRes.TargetStrokes,
				GoodParts:     qualityRes.GoodParts,
				ScrapParts:    qualityRes.ScrapParts,
				EnergyKWh:     co2Footprint.EnergyKWh,
				Co2Kg:         co2Footprint.Co2Kg,
				Co2Factor:     co2Footprint.Factor,

				Availability: availabilityRes.Availability,
				Performance:  performanceRes.Performance,
				Quality:      qualityRes.Quality,
				OEE:          oee_,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := storage.InsertShift(ctx, pool, record); err != nil {
				log.Printf("Schicht speichern fehlgeschlagen: %v", err)
			}
			cancel()

			shiftStart = now                          // neue Schicht beginnt jetzt
			shiftTimer.Reset(cfg.Kpis.Shift_duration) // Timer für die nächste Schicht
		}
	}

}
