package spdx

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type errReadCloser struct{}

func (e errReadCloser) Read(_ []byte) (int, error) { return 0, errors.New("read error") }
func (e errReadCloser) Close() error               { return nil }

func TestNewClientDefaultsAndNilHTTPFallback(t *testing.T) {
	client := NewClient()
	if client.baseURL != defaultBaseURL {
		t.Fatalf("unexpected default base URL: %q", client.baseURL)
	}
	if client.http == nil || client.http.Timeout != 10*time.Second {
		t.Fatalf("unexpected default timeout")
	}

	client2 := NewClientWithBase("https://example.test", nil)
	if client2.http == nil || client2.http.Timeout != 10*time.Second {
		t.Fatalf("expected default timeout for nil http client")
	}
}

func TestFetchAndParseFailuresMapToSourceUnavailable(t *testing.T) {
	badJSONClient := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/licenses.json" {
				return httpResponse(http.StatusOK, `{"licenses":`), nil
			}
			return httpResponse(http.StatusOK, `{"licenseId":"MIT","name":"MIT","licenseText":""}`), nil
		}),
	})
	_, err := badJSONClient.FetchIndex(context.Background())
	if !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source error for invalid index json, got %v", err)
	}

	_, err = badJSONClient.FetchDetail(context.Background(), "MIT")
	if !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source error for invalid detail payload, got %v", err)
	}
}

func TestGetReturnsErrorsForStatusAndReadFailures(t *testing.T) {
	statusClient := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return httpResponse(http.StatusTeapot, "nope"), nil
		}),
	})
	_, err := statusClient.FetchDetail(context.Background(), "MIT")
	if !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source error for bad status, got %v", err)
	}

	readErrClient := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       errReadCloser{},
				Header:     make(http.Header),
			}, nil
		}),
	})
	_, err = readErrClient.FetchDetail(context.Background(), "MIT")
	if !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source error for read failure, got %v", err)
	}
}
