package httpapi

import "context"

// ModelProvider is deliberately isolated from authorization and persistence.
type ModelProvider interface {
	Complete(ctx context.Context, input string) (string, error)
}

// MockProvider is deterministic and performs no network or external action.
type MockProvider struct{}

func (MockProvider) Complete(_ context.Context, input string) (string, error) {
	return "JARVIS (mock): recibí tu mensaje: " + input, nil
}
