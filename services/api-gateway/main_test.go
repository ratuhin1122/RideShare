package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	if body := strings.TrimSpace(response.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("body = %q, want {\"status\":\"ok\"}", body)
	}
}

func TestHealthRejectsNonGetMethods(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if allow := response.Header().Get("Allow"); allow != "GET, OPTIONS" {
		t.Fatalf("Allow = %q, want GET, OPTIONS", allow)
	}
}

func TestCORSAllowsConfiguredFrontend(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", defaultFrontendOrigin)
	request.Header.Set("Access-Control-Request-Method", "GET")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != defaultFrontendOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, defaultFrontendOrigin)
	}
	if allowMethods := response.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(allowMethods, "GET") {
		t.Fatalf("Access-Control-Allow-Methods = %q, want it to include GET", allowMethods)
	}
	if vary := response.Header().Get("Vary"); vary != "Origin" {
		t.Fatalf("Vary = %q, want Origin", vary)
	}
}

func TestCORSRejectsUnconfiguredFrontendPreflight(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want no allowed origin", allowOrigin)
	}
}
