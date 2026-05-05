package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"zorua-api/internal/configuration"
	"zorua-api/internal/routes/users"
	"zorua-api/pkg/logging"
)

const VERSION = "0.1.0a"

func main() {
	logging.Logger.Info("Starting zorua.win", "version", VERSION)

	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowCredentials: true,
		AllowOrigins:     []string{"*"},
		AllowWildcard:    true,
		ExposeHeaders:    []string{"*"},
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
	}))

	{
		users.Add(r.Group("/api/users"))
	}

	logging.Logger.Info("Successfully started server.", "addr", configuration.Cfg.Server.BindAddress)
	if err := r.Run(configuration.Cfg.Server.BindAddress); err != nil {
		logging.Logger.Fatal("Failed to start server.", "error", err.Error())
	}
}
