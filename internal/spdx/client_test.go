package spdx

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestFetchIndexRetriesOnceOnFailure(t *testing.T) {
	var attempts int32
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/licenses.json" {
				return httpResponse(http.StatusNotFound, "not found"), nil
			}
			n := atomic.AddInt32(&attempts, 1)
			if n == 1 {
				return httpResponse(http.StatusBadGateway, "temporary failure"), nil
			}
			return httpResponse(http.StatusOK, `{"licenses":[{"licenseId":"MIT","name":"MIT License"}]}`), nil
		}),
	})
	index, err := client.FetchIndex(context.Background())
	if err != nil {
		t.Fatalf("FetchIndex() error = %v", err)
	}
	if len(index.Licenses) != 1 {
		t.Fatalf("expected 1 license, got %d", len(index.Licenses))
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}
}

func TestFetchIndexFailsAfterRetryExhaustion(t *testing.T) {
	var attempts int32
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			atomic.AddInt32(&attempts, 1)
			return httpResponse(http.StatusServiceUnavailable, "always failing"), nil
		}),
	})
	_, err := client.FetchIndex(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}
}

func TestFetchIndexTimeout(t *testing.T) {
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		}),
	})
	_, err := client.FetchIndex(context.Background())
	if err == nil {
		t.Fatalf("expected timeout error")
	}
	if !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source unavailable error wrapper, got %v", err)
	}
}
