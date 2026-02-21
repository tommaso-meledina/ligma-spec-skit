package spdx

import (
	"context"
	"net/http"
	"testing"
)

func TestResolveCanonicalIDCaseInsensitive(t *testing.T) {
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return httpResponse(http.StatusOK, `{"licenses":[{"licenseId":"Apache-2.0","name":"Apache License 2.0"}]}`), nil
		}),
	})
	id, err := client.ResolveCanonicalID(context.Background(), "apache-2.0")
	if err != nil {
		t.Fatalf("ResolveCanonicalID() error = %v", err)
	}
	if id != "Apache-2.0" {
		t.Fatalf("expected Apache-2.0, got %q", id)
	}
}

func TestResolveCanonicalIDUnknown(t *testing.T) {
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return httpResponse(http.StatusOK, `{"licenses":[{"licenseId":"MIT","name":"MIT License"}]}`), nil
		}),
	})
	_, err := client.ResolveCanonicalID(context.Background(), "NOPE")
	if err == nil {
		t.Fatalf("expected unknown-id error")
	}
}
