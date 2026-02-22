package spdx

import (
	"context"
	"net/http"
	"testing"
)

func TestFetchIndexParsesLicenseListForLSPath(t *testing.T) {
	client := NewClientWithBase("https://example.test", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/licenses.json" {
				return httpResponse(http.StatusNotFound, "not found"), nil
			}
			return httpResponse(http.StatusOK, `{"licenses":[{"licenseId":"Zlib","name":"zlib License"},{"licenseId":"MIT","name":"MIT License"}]}`), nil
		}),
	})
	index, err := client.FetchIndex(context.Background())
	if err != nil {
		t.Fatalf("FetchIndex() error = %v", err)
	}
	ids := ExtractSortedIDs(index)
	if len(ids) != 2 || ids[0] != "MIT" || ids[1] != "Zlib" {
		t.Fatalf("unexpected sorted IDs: %#v", ids)
	}
}
