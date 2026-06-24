package server

import (
	"blipt/src/handler"

	"github.com/gin-gonic/gin"
)

// Initialize server
func StartServer() *gin.Engine {
	router := gin.Default()
	router.Static("/css/", "./src/templates/css")
	router.Static("/scripts/", "./src/templates/scripts")
	router.Static("/icons/", "./src/templates/icons")
	router.Static("/resources/", "./src/templates/resources")
	router.LoadHTMLGlob("src/templates/pages/*")

	// base routes
	{
		router.GET("/info", handler.GetInfo)
		router.GET("/", handler.GetHome)
	}

	api := router.Group("/api")
	{
		api.GET("/map", handler.GetMap)
		api.GET("/blips", handler.GetBlips)
	}

	return router
}
