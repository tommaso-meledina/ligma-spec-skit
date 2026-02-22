package spdx

import (
	"context"
	"net/http"
	"testing"
)

func TestFetchDetailReturnsLicenseText(t *testing.T) {
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/details/MIT.json" {
				return httpResponse(http.StatusNotFound, "not found"), nil
			}
			return httpResponse(http.StatusOK, `{"licenseId":"MIT","name":"MIT License","licenseText":"Permission is hereby granted..."}`), nil
		}),
	})
	doc, err := client.FetchDetail(context.Background(), "MIT")
	if err != nil {
		t.Fatalf("FetchDetail() error = %v", err)
	}
	if doc.LicenseText == "" {
		t.Fatalf("expected non-empty license text")
	}
}
