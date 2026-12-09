package repository

import "context"

// Memory is a minimal in-memory adapter for the greeting repository port.
type Memory struct{}

func NewMemory() *Memory {
	return &Memory{}
}

func (*Memory) Greeting(_ context.Context, name string) (string, error) {
	return "Hello, " + name + "!", nil
}
