package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dignelidxdx/go-algorithms-lab/internal/repository"
	"github.com/dignelidxdx/go-algorithms-lab/internal/service"
)

func TestHTTPFlow(t *testing.T) {
	// Build the same dependency graph as cmd/server, using an in-memory repository.
	repo := repository.NewMemory()
	app := service.New(repo)
	handler := New(app)

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "health check",
			path:       "/health",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "greeting",
			path:       "/hello?name=Go",
			wantStatus: http.StatusOK,
			wantBody:   `{"message":"Hello, Go!"}`,
		},
		{
			name:       "default greeting",
			path:       "/hello",
			wantStatus: http.StatusOK,
			wantBody:   `{"message":"Hello, world!"}`,
		},
		{
			name:       "unknown route",
			path:       "/missing",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(response.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", response.Body.String(), tt.wantBody)
			}
		})
	}
}
