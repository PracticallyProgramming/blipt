package main

import (
	"blipt/data"
	"blipt/server"
	"os"

	"github.com/sirupsen/logrus"
)

func main() {

	err := data.Init()
	if err != nil {
		logrus.Error("Error initializing world manifest. Shutting down.")
		return
	}

	logrus.Info("World manifest successfully initialized.")

	// Start server
	router := server.StartServer()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}
