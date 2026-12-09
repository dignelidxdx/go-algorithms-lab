package controller

import (
	"context"
	"encoding/json"
	"net/http"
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

func (h *HTTP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/health":
		w.WriteHeader(http.StatusNoContent)
	case "/hello":
		message, err := h.greeter.Greet(r.Context(), r.URL.Query().Get("name"))
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"message": message}); err != nil {
			return
		}
	default:
		http.NotFound(w, r)
	}
}
