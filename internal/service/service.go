package service

import (
	"context"
	"strings"
)

// GreetingRepository is the storage port required by the service.
type GreetingRepository interface {
	Greeting(context.Context, string) (string, error)
}

// Service contains application behavior and depends on an abstraction.
type Service struct {
	greetings GreetingRepository
}

func New(greetings GreetingRepository) *Service {
	return &Service{greetings: greetings}
}

func (s *Service) Greet(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return s.greetings.Greeting(ctx, name)
}
