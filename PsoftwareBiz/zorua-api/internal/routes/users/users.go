package users

import (
	"github.com/gin-gonic/gin"
	"zorua-api/internal/configuration"
	"zorua-api/internal/database"
	"zorua-api/internal/middleware"
)

var db = database.New(configuration.Cfg.Redis.Host, configuration.Cfg.Redis.Password, configuration.Cfg.Redis.Db)

type Route struct{}

func Add(g *gin.RouterGroup) {
	route := Route{}

	g.Use(middleware.Auth())
	g.GET("/all", route.All)
	g.GET("/get", route.Get)
	g.POST("/create", route.Create)
	g.POST("/delete", route.Delete)
	g.POST("/set", route.Set)
}
