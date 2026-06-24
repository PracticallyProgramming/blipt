package handler

import (
	"blipt/data"
	"blipt/src/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Handler for GET /info
func GetMap(c *gin.Context) {
	logrus.Info("GetInfo called")
	c.JSON(http.StatusOK, model.HttpResponse{Status: "ok"})
}

func GetBlips(c *gin.Context) {
	logrus.Info("GetBlips called")
	c.JSON(http.StatusOK, model.HttpResponse{Status: "ok", Payload: data.World})
}
