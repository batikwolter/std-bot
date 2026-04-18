package gowa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	stdhttp "net/http"
	"strings"
	"time"
)

// Client wraps HTTP access to GOWA gateway.
type Client struct {
	baseURL string
	apiKey  string
	http    *stdhttp.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &stdhttp.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) PostJSON(ctx context.Context, path string, reqBody any, out any) error {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return WrapAdapterError("marshal request", err)
	}

	req, err := stdhttp.NewRequestWithContext(ctx, stdhttp.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return WrapAdapterError("build request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return WrapAdapterError("do request", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return WrapAdapterError("gowa non-success", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(raw)))
	}

	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return WrapAdapterError("decode response", err)
	}
	return nil
}
