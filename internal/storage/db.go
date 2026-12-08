package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url) // Pool nutzen, weil er automatisch retried, wenn Connection failed. Es wird insgesamt allerdings nur eine Conenction benötigt, weil nur die Main-Goroutine läuft.
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func InsertShift(ctx context.Context, pool *pgxpool.Pool, r ShiftRecord) error {
	_, err := pool.Exec(ctx, `
			INSERT INTO shift_kpi (
				machine, shift_start, shift_end,
				planned_time_s, runtime_s,
				actual_strokes, target_strokes,
				good_parts, scrap_parts,
				energy_kwh, co2_kg, co2_factor,
				availability, performance, quality, oee
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		r.Machine, r.ShiftStart, r.ShiftEnd,
		r.PlannedTimeS, r.RuntimeS,
		r.ActualStrokes, r.TargetStrokes,
		r.GoodParts, r.ScrapParts,
		r.EnergyKWh, r.Co2Kg, r.Co2Factor,
		r.Availability, r.Performance, r.Quality, r.OEE,
	)
	return err
}

func InsertLive(ctx context.Context, pool *pgxpool.Pool, r LiveRecord) error {
	_, err := pool.Exec(ctx, `
			INSERT INTO kpi_live (
				time,
				machine,
				availability,
				performance,
				quality,
				oee
			) VALUES ($1, $2, $3, $4, $5, $6)`,
		r.Time, r.Machine, r.Availability,
		r.Performance, r.Quality, r.OEE,
	)
	return err
}
