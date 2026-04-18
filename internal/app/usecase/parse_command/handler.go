package parse_command

import "strings"

type Handler struct{}

type Request struct {
	Text string
}

type Response struct {
	Command   string
	Args      []string
	IsCommand bool
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Execute(req Request) (Response, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return Response{}, nil
	}

	normalized := strings.ToLower(text)
	if normalized == "ping" {
		return Response{Command: "ping", IsCommand: true}, nil
	}
	if normalized == "inv" || strings.HasPrefix(normalized, "inv ") {
		args := strings.Fields(strings.TrimSpace(text[3:]))
		return Response{Command: "inv", Args: args, IsCommand: true}, nil
	}

	if !strings.HasPrefix(text, "/") {
		return Response{}, nil
	}

	parts := strings.Fields(strings.TrimPrefix(text, "/"))
	if len(parts) == 0 {
		return Response{}, nil
	}

	resp := Response{Command: strings.ToLower(parts[0]), IsCommand: true}
	if len(parts) > 1 {
		resp.Args = parts[1:]
	}
	return resp, nil
}
