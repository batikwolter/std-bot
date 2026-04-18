package dto

// SendMessageRequest is provider-facing request model for GOWA text endpoint.
type SendMessageRequest struct {
	Phone    string `json:"phone,omitempty"`
	To       string `json:"to,omitempty"`
	Text     string `json:"text"`
	DeviceID string `json:"deviceId,omitempty"`
}

type SendMessageResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	MessageID string `json:"message_id,omitempty"`
	Status    string `json:"status,omitempty"`
	Results   struct {
		MessageID string `json:"message_id"`
		Status    string `json:"status"`
	} `json:"results"`
}

type SendFileRequest struct {
	Phone    string
	Caption  string
	Filename string
	FileData []byte
	DeviceID string
}
