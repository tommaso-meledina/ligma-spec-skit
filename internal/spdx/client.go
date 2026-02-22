package spdx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultBaseURL = "https://raw.githubusercontent.com/spdx/license-list-data/main/json"

var (
	ErrSourceUnavailable = errors.New("SPDX source unavailable")
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient() *Client {
	return NewClientWithBase(defaultBaseURL, &http.Client{Timeout: 10 * time.Second})
}

func NewClientWithBase(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{
		baseURL: baseURL,
		http:    httpClient,
	}
}

func (c *Client) FetchIndex(ctx context.Context) (LicenseIndex, error) {
	payload, err := c.getWithRetry(ctx, c.baseURL+"/licenses.json")
	if err != nil {
		return LicenseIndex{}, err
	}
	index, err := ParseLicenseIndex(payload)
	if err != nil {
		return LicenseIndex{}, fmt.Errorf("%w: %v", ErrSourceUnavailable, err)
	}
	return index, nil
}

func (c *Client) ResolveCanonicalID(ctx context.Context, rawID string) (string, error) {
	index, err := c.FetchIndex(ctx)
	if err != nil {
		return "", err
	}
	return ResolveCanonicalFromIndex(index, rawID)
}

func (c *Client) FetchDetail(ctx context.Context, canonicalID string) (LicenseDocument, error) {
	url := fmt.Sprintf("%s/details/%s.json", c.baseURL, canonicalID)
	payload, err := c.getWithRetry(ctx, url)
	if err != nil {
		return LicenseDocument{}, err
	}
	doc, err := ParseLicenseDocument(payload)
	if err != nil {
		return LicenseDocument{}, fmt.Errorf("%w: %v", ErrSourceUnavailable, err)
	}
	return doc, nil
}

func (c *Client) getWithRetry(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		body, err := c.get(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("%w: %v", ErrSourceUnavailable, lastErr)
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return payload, nil
}
