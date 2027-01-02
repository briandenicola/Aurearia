package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// maxOpenAICompatErrorBody bounds how much of an error response is kept for
// logs and messages.
const maxOpenAICompatErrorBody = 2048

// OpenAICompatService talks to any server that implements the OpenAI chat
// completions API (vLLM, llama.cpp server, LM Studio, LocalAI, hosted
// endpoints). BaseURL is the API root, usually ending in /v1.
type OpenAICompatService struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
	logger  *Logger
}

func NewOpenAICompatService(baseURL, apiKey string, timeoutSeconds int, logger *Logger) *OpenAICompatService {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 300
	}
	return &OpenAICompatService{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Client:  &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
		logger:  logger,
	}
}

type openAICompatContentPart struct {
	Type     string                `json:"type"`
	Text     string                `json:"text,omitempty"`
	ImageURL *openAICompatImageURL `json:"image_url,omitempty"`
}

type openAICompatImageURL struct {
	URL string `json:"url"`
}

type openAICompatMessage struct {
	Role    string                    `json:"role"`
	Content []openAICompatContentPart `json:"content"`
}

type openAICompatChatRequest struct {
	Model    string                `json:"model"`
	Messages []openAICompatMessage `json:"messages"`
	Stream   bool                  `json:"stream"`
}

type openAICompatChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// ExtractTextFromImage sends the image as a data URL with the prompt and
// returns the model's reply. The model must accept image input.
func (s *OpenAICompatService) ExtractTextFromImage(imageData []byte, model string, prompt string) (string, error) {
	if model == "" {
		return "", fmt.Errorf("no model configured")
	}
	mimeType := http.DetectContentType(imageData)
	if !strings.HasPrefix(mimeType, "image/") {
		return "", fmt.Errorf("upload is not an image (detected %s)", mimeType)
	}
	s.logger.Debug("openai-compat", "ExtractText: model=%s, image_size=%d bytes, type=%s", model, len(imageData), mimeType)

	body, err := json.Marshal(openAICompatChatRequest{
		Model: model,
		Messages: []openAICompatMessage{{
			Role: "user",
			Content: []openAICompatContentPart{
				{Type: "text", Text: prompt},
				{Type: "image_url", ImageURL: &openAICompatImageURL{
					URL: "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(imageData),
				}},
			},
		}},
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := s.do(s.Client, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenAI-compatible server returned status %d: %s", resp.StatusCode, readErrorBody(resp.Body))
	}

	var result openAICompatChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("response contained no choices")
	}
	return result.Choices[0].Message.Content, nil
}

// CheckModel lists the server's models and reports whether the configured one
// is among them. Being listed does not prove the model accepts images.
func (s *OpenAICompatService) CheckModel(model string) (bool, string) {
	if s.BaseURL == "" {
		return false, "OpenAI-compatible base URL is not configured"
	}
	if model == "" {
		return false, "OpenAI-compatible model is not configured"
	}

	resp, err := s.do(&http.Client{Timeout: 5 * time.Second}, http.MethodGet, "/models", nil)
	if err != nil {
		msg := fmt.Sprintf("Cannot connect to OpenAI-compatible server at %s", s.BaseURL)
		s.logger.Warn("openai-compat", "%s: %v", msg, err)
		return false, msg
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("OpenAI-compatible server returned status %d listing models", resp.StatusCode)
		s.logger.Warn("openai-compat", "%s: %s", msg, readErrorBody(resp.Body))
		return false, msg
	}

	var listing struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return false, "Invalid model list from OpenAI-compatible server"
	}
	for _, entry := range listing.Data {
		if entry.ID == model {
			return true, fmt.Sprintf("Model '%s' is available", model)
		}
	}
	return false, fmt.Sprintf("Model '%s' is not listed by the server", model)
}

func (s *OpenAICompatService) do(client *http.Client, method, path string, body []byte) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, s.BaseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.APIKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call OpenAI-compatible server: %w", err)
	}
	return resp, nil
}

func readErrorBody(r io.Reader) string {
	data, _ := io.ReadAll(io.LimitReader(r, maxOpenAICompatErrorBody))
	return strings.TrimSpace(string(data))
}

// VisionTextExtractor reads text from an image with the configured local
// vision model.
type VisionTextExtractor interface {
	ExtractTextFromImage(imageData []byte, model string, prompt string) (string, error)
	CheckModel(model string) (bool, string)
}

// VisionTarget is the extractor chosen for the current settings, with the
// model and a human-readable provider name for messages.
type VisionTarget struct {
	Extractor VisionTextExtractor
	Model     string
	Provider  string
	URL       string
}

// ResolveVisionTarget picks the backend for image text extraction. It uses
// the OpenAI-compatible server when that is the selected AI provider and
// Ollama otherwise, as before the OpenAI-compatible provider existed.
func (s *SettingsService) ResolveVisionTarget(timeoutSeconds int, logger *Logger) VisionTarget {
	if s.GetSetting(SettingAIProvider) == ProviderOpenAICompatible {
		url := s.GetSetting(SettingOpenAICompatURL)
		if timeoutSeconds <= 0 {
			timeoutSeconds = settingInt(s.GetSetting(SettingOpenAICompatTimeout))
		}
		return VisionTarget{
			Extractor: NewOpenAICompatService(url, s.GetSetting(SettingOpenAICompatAPIKey), timeoutSeconds, logger),
			Model:     s.GetSetting(SettingOpenAICompatModel),
			Provider:  "OpenAI-compatible server",
			URL:       url,
		}
	}
	url := s.GetSetting(SettingOllamaURL)
	if timeoutSeconds <= 0 {
		timeoutSeconds = settingInt(s.GetSetting(SettingOllamaTimeout))
	}
	return VisionTarget{
		Extractor: NewOllamaService(url, timeoutSeconds, logger),
		Model:     s.GetSetting(SettingOllamaModel),
		Provider:  "Ollama",
		URL:       url,
	}
}
