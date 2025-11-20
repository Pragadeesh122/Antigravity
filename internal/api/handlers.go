package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

func GetHello(c *gin.Context) {
	c.String(http.StatusOK, "Hello, World!")
}
