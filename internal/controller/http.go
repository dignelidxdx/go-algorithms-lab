package controller

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Greeter interface {
	Greet(context.Context, string) (string, error)
}

// HTTP adapts HTTP requests to the application service.
type HTTP struct {
	greeter Greeter
}

func New(greeter Greeter) *HTTP {
	return &HTTP{greeter: greeter}
}

func (h *HTTP) Health(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func (h *HTTP) Hello(c *gin.Context) {
	message, err := h.greeter.Greet(c.Request.Context(), c.Query("name"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": message})
}
