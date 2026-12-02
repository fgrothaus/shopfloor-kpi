package main

import (
	"encoding/json"
	"flag"
	"log"

	config "github.com/fgrothaus/shopfloor-kpi/internal/config"
	oee "github.com/fgrothaus/shopfloor-kpi/internal/kpi"
	model "github.com/fgrothaus/shopfloor-kpi/internal/model"
	mqtt_broker "github.com/fgrothaus/shopfloor-kpi/internal/mqtt"
)

// main ist die Main-Goroutine und blockiert den Prozess, wenn der messageChannel leer ist.
func main() {
	cfg, err := config.LoadConfig("../../configs/config.toml")
	if err != nil {
		log.Fatalf("Konfiguration: %v", err)
	}
	//***TODO: Schicht (TOML) einbeziehen, sodass nach der Schicht die Quali,Verf.,Leistung,OEE wieder zurückgesetzt werden und persistiert werden (DB)

	topic := flag.String("topic", "presse_01/measurement", "The topic name to/from which to publish/subscribe")
	broker := flag.String("broker", "tcp://localhost:1883", "The broker URI. ex: tcp://10.10.1.1:1883")
	id := flag.String("id", "shopfloor-kpi", "The ClientID (optional)")
	qos := flag.Int("qos", 0, "The Quality of Service 0,1,2 (default 0)")
	flag.Parse()

	client, messageChannel := mqtt_broker.SubConnect(broker, id)
	defer client.Disconnect(250)

	if err := mqtt_broker.Subscribe(client, topic, byte(*qos)); err != nil {
		log.Fatalf("subscribe: %v", err)
	}

	for msg := range messageChannel {

		var m model.Measurement
		if err := json.Unmarshal([]byte(msg[1]), &m); err != nil {
			log.Printf("ungültige Nachricht: %v", err)
			continue
		}

		switch m.Signal {
		case "ns=2;s=Presse_01.GoodParts", "ns=2;s=Presse_01.ScrapParts":
			//quality := oee.CalculateQuality(m)
			//log.Printf("Received message on topic %s: %s", msg[0], msg[1])
			//log.Printf("%v", quality)
		case "ns=2;s=Presse_01.State":
			availability := oee.CalculateAvailability(m, cfg)
			log.Printf("Received message on topic %s: %s", msg[0], msg[1])
			log.Printf("%v", availability)
		}

	}

}
