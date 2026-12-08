CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE shift_kpi (
    id              SERIAL PRIMARY KEY,
    machine         TEXT        NOT NULL,
    shift_start     TIMESTAMPTZ NOT NULL,
    shift_end       TIMESTAMPTZ NOT NULL,
    planned_time_s  DOUBLE PRECISION,
    runtime_s       DOUBLE PRECISION,
    actual_strokes  DOUBLE PRECISION,
    target_strokes  DOUBLE PRECISION,
    good_parts      DOUBLE PRECISION,
    scrap_parts     DOUBLE PRECISION,
    energy_kwh      DOUBLE PRECISION,
    co2_factor		DOUBLE PRECISION,
    co2_kg          DOUBLE PRECISION,
    availability    DOUBLE PRECISION,
    performance     DOUBLE PRECISION,
    quality         DOUBLE PRECISION,
    oee             DOUBLE PRECISION
);


CREATE TABLE kpi_live (
    time          TIMESTAMPTZ NOT NULL,
    machine       TEXT        NOT NULL,
    availability  DOUBLE PRECISION,
    performance   DOUBLE PRECISION,
    quality       DOUBLE PRECISION,
    oee           DOUBLE PRECISION
);

SELECT create_hypertable('kpi_live', 'time');