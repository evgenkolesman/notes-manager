package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var _ Model = (*OpenAI)(nil)

// OpenAI is a model behind an OpenAI-compatible API: Ollama, LM Studio and other local servers.
type OpenAI struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewOpenAI(baseURL, model string) *OpenAI {
	return &OpenAI{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 2 * time.Minute}, // local models are slow
	}
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools"`
}

type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

func (o *OpenAI) Ask(ctx context.Context, messages []Message, tools []Tool) (Message, error) {
	body, err := json.Marshal(chatRequest{Model: o.model, Messages: messages, Tools: tools})
	if err != nil {
		return Message{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Message{}, fmt.Errorf("%w: %w", ErrModel, err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := o.client.Do(request)
	if err != nil {
		return Message{}, fmt.Errorf("%w: %w", ErrModel, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		details, _ := io.ReadAll(io.LimitReader(response.Body, 500)) // only for the log
		return Message{}, fmt.Errorf("%w: status %d: %s", ErrModel, response.StatusCode, details)
	}
	var decoded chatResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return Message{}, fmt.Errorf("%w: %w", ErrModel, err)
	}
	if len(decoded.Choices) == 0 {
		return Message{}, fmt.Errorf("%w: an answer without choices", ErrModel)
	}
	return decoded.Choices[0].Message, nil
}
