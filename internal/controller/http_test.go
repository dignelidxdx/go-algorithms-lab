package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeGreeter struct{}

func (fakeGreeter) Greet(_ context.Context, name string) (string, error) {
	return "Hello, " + name + "!", nil
}

func TestHello(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := New(fakeGreeter{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/hello?name=Go", nil)

	handler.Hello(context)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), `{"message":"Hello, Go!"}`; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := New(fakeGreeter{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/health", nil)

	handler.Health(context)

	if got := context.Writer.Status(); got != http.StatusNoContent {
		t.Errorf("status = %d, want %d", got, http.StatusNoContent)
	}
}
