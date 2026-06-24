package handler

import (
	"blipt/src/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Handler for GET /info
func GetInfo(c *gin.Context) {
	logrus.Info("GetInfo called")
	c.JSON(http.StatusOK, model.HttpResponse{Status: "ok"})
}

// Handler for GET /
func GetHome(c *gin.Context) {
	logrus.Info("GetHome called")
	c.HTML(http.StatusOK, "map.html", nil)
}
