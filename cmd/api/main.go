package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"daniel/fintech/v2/internal/config"
	"daniel/fintech/v2/internal/shared/database"
	"daniel/fintech/v2/internal/shared/middleware"

	"daniel/fintech/v2/internal/health"
)

func main() {
	cfg := config.Load()

	db, err := database.NewSQLite(cfg.DatabaseDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	api := r.Group("/api")

	health.RegisterRoutes(api)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}