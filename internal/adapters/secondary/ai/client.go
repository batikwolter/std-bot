package ai

import "context"

// Client is placeholder AI adapter implementation.
type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) GenerateText(_ context.Context, prompt string, _ map[string]any) (string, error) {
	// TODO: replace with real LLM provider integration.
	return "", nil
}
