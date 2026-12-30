package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword(hash, "correct horse battery staple") {
		t.Fatal("password did not verify")
	}
	if verifyPassword(hash, "wrong password") {
		t.Fatal("wrong password verified")
	}
	if _, err := hashPassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
}

func TestProtectedRoutesRequireBearerToken(t *testing.T) {
	handler := NewCoreHandler(nil, MockProvider{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/sessions", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}
}

func TestMockProviderIsDeterministic(t *testing.T) {
	got, err := (MockProvider{}).Complete(context.Background(), "hello")
	if err != nil {
		t.Fatal(err)
	}
	if got != "JARVIS (mock): recibí tu mensaje: hello" {
		t.Fatalf("unexpected response: %q", got)
	}
}
