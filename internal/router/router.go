package router

import (
	"github.com/dignelidxdx/go-algorithms-lab/internal/controller"
	"github.com/gin-gonic/gin"
)

// New builds the HTTP router and registers application routes.
func New(httpController *controller.HTTP) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", httpController.Health)
	r.GET("/hello", httpController.Hello)

	return r
}
