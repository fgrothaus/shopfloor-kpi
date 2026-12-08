package storage

import "time"

type LiveRecord struct {
	Time         time.Time
	Machine      string
	Availability float64
	Performance  float64
	Quality      float64
	OEE          float64
}
