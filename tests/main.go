package main

import (
	"context"
	"fmt"
	"log"
	"os"

	config "github.com/fgrothaus/shopfloor-kpi/internal/config"
	"github.com/jackc/pgx/v5"
)

func main() {

	cfg, err := config.LoadConfig("../configs/config.toml")
	if err != nil {
		log.Fatalf("Konfiguration: %v", err)
	}
	conn, err := pgx.Connect(context.Background(), cfg.Database.Url)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	var name string
	var weight int64
	err = conn.QueryRow(context.Background(), "select name, weight from widgets where id=$1", 42).Scan(&name, &weight)
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(name, weight)
}
