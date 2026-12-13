package main

import (
	"bw-erp/api"
	"bw-erp/api/handlers"
	"bw-erp/config"
	"bw-erp/storage"
	"bw-erp/storage/postgres"
	"fmt"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

func main() {
	cfg, _ := config.LoadConfig()

	psqlConnString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUserName,
		cfg.DBUserPassword,
		cfg.DBName,
	)

	var stg storage.StorageI
	tempDB, err := sqlx.Connect("postgres", psqlConnString)
	if err != nil {
		panic(err)
	}
	stg = storage.NewStoragePg(tempDB)
	// Baza ulanishlari havzasi: ochiq, band, kutayotgan ulanishlar (go_sql_*).
	prometheus.MustRegister(collectors.NewDBStatsCollector(tempDB.DB, "bwerp"))

	h := handlers.NewHandler(stg, cfg)
	h.RequestLogAdd = postgres.NewRequestLogWriter(tempDB).Add
	h.ClientEventsAdd = postgres.NewClientEventWriter(tempDB).Add

	r := api.SetUpRouter(h, cfg)
	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}
	server.ListenAndServe()
}
