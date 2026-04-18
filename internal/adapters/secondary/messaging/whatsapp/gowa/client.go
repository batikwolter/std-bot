package gowa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	stdhttp "net/http"
	"strings"
	"time"
)

// Client wraps HTTP access to GOWA gateway.
type Client struct {
	baseURL  string
	apiKey   string
	username string
	password string
	http     *stdhttp.Client
}

func NewClient(baseURL, apiKey, username, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		apiKey:   apiKey,
		username: username,
		password: password,
		http:     &stdhttp.Client{Timeout: 15 * time.Second},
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
	c.applyAuthHeaders(req)

	return c.do(req, out)
}

func (c *Client) PostMultipartFile(ctx context.Context, path string, fileField string, fileName string, fileData []byte, fields map[string]string, headers map[string]string, out any) error {
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)

	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			return WrapAdapterError("write multipart field", err)
		}
	}
	part, err := writer.CreateFormFile(fileField, fileName)
	if err != nil {
		return WrapAdapterError("create multipart file", err)
	}
	if _, err := part.Write(fileData); err != nil {
		return WrapAdapterError("write multipart file", err)
	}
	if err := writer.Close(); err != nil {
		return WrapAdapterError("close multipart writer", err)
	}

	req, err := stdhttp.NewRequestWithContext(ctx, stdhttp.MethodPost, c.baseURL+path, buf)
	if err != nil {
		return WrapAdapterError("build multipart request", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.applyAuthHeaders(req)

	return c.do(req, out)
}

func (c *Client) applyAuthHeaders(req *stdhttp.Request) {
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	if c.username != "" || c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}
}

func (c *Client) do(req *stdhttp.Request, out any) error {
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
