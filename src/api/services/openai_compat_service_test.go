package services

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

// A minimal PNG header is enough for http.DetectContentType to say image/png.
var pngBytes = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func TestOpenAICompatExtractTextSendsImageAsDataURL(t *testing.T) {
	var gotAuth string
	var got openAICompatChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"CNG Keystone 18, Lot 24"}}]}`))
	}))
	defer server.Close()

	svc := NewOpenAICompatService(server.URL+"/v1/", "sk-local", 5, NewLogger(10))
	text, err := svc.ExtractTextFromImage(pngBytes, "qwen2.5-vl", "Extract the text.")
	if err != nil {
		t.Fatalf("ExtractTextFromImage: %v", err)
	}
	if text != "CNG Keystone 18, Lot 24" {
		t.Fatalf("text = %q", text)
	}
	if gotAuth != "Bearer sk-local" {
		t.Fatalf("Authorization = %q, want bearer key", gotAuth)
	}
	if got.Model != "qwen2.5-vl" || got.Stream || len(got.Messages) != 1 {
		t.Fatalf("request = %+v", got)
	}
	parts := got.Messages[0].Content
	if len(parts) != 2 || parts[0].Type != "text" || parts[0].Text != "Extract the text." || parts[1].Type != "image_url" {
		t.Fatalf("content parts = %+v", parts)
	}
	wantURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	if parts[1].ImageURL == nil || parts[1].ImageURL.URL != wantURL {
		t.Fatalf("image_url = %+v, want PNG data URL", parts[1].ImageURL)
	}
}

func TestOpenAICompatExtractTextErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("sent Authorization with no key configured")
		}
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"model does not support images"}`))
	}))
	defer server.Close()
	svc := NewOpenAICompatService(server.URL, "", 5, NewLogger(10))

	if _, err := svc.ExtractTextFromImage(pngBytes, "text-only", "p"); err == nil || !strings.Contains(err.Error(), "status 400") || !strings.Contains(err.Error(), "does not support images") {
		t.Fatalf("err = %v, want status 400 with server message", err)
	}
	if _, err := svc.ExtractTextFromImage([]byte("plain text"), "m", "p"); err == nil || !strings.Contains(err.Error(), "not an image") {
		t.Fatalf("err = %v, want not-an-image", err)
	}
	if _, err := svc.ExtractTextFromImage(pngBytes, "", "p"); err == nil || !strings.Contains(err.Error(), "no model") {
		t.Fatalf("err = %v, want no-model", err)
	}
}

func TestOpenAICompatCheckModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"object":"list","data":[{"id":"qwen2.5-vl"},{"id":"llama-3.2-vision"}]}`))
	}))
	defer server.Close()
	svc := NewOpenAICompatService(server.URL+"/v1", "", 5, NewLogger(10))

	if ok, msg := svc.CheckModel("llama-3.2-vision"); !ok {
		t.Fatalf("listed model reported unavailable: %s", msg)
	}
	if ok, msg := svc.CheckModel("missing-model"); ok || !strings.Contains(msg, "not listed") {
		t.Fatalf("CheckModel(missing) = %v, %q", ok, msg)
	}
	if ok, msg := svc.CheckModel(""); ok || !strings.Contains(msg, "model is not configured") {
		t.Fatalf("CheckModel(\"\") = %v, %q", ok, msg)
	}
	unreachable := NewOpenAICompatService("http://127.0.0.1:1/v1", "", 5, NewLogger(10))
	if ok, msg := unreachable.CheckModel("m"); ok || !strings.Contains(msg, "Cannot connect") {
		t.Fatalf("unreachable CheckModel = %v, %q", ok, msg)
	}
	if ok, msg := NewOpenAICompatService("", "", 5, NewLogger(10)).CheckModel("m"); ok || !strings.Contains(msg, "base URL") {
		t.Fatalf("unconfigured CheckModel = %v, %q", ok, msg)
	}
}

func TestResolveLLMConfigOpenAICompatible(t *testing.T) {
	svc, db := newTestSettingsService(t)
	db.Create(&models.AppSetting{Key: SettingAIProvider, Value: ProviderOpenAICompatible})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatURL, Value: "http://vllm:8000/v1"})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatModel, Value: "qwen3"})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatAPIKey, Value: "sk-local"})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatToolsEnabled, Value: "true"})
	db.Create(&models.AppSetting{Key: SettingSearXNGURL, Value: "http://searxng:8080"})
	db.Create(&models.AppSetting{Key: SettingOllamaURL, Value: "http://ollama:11434"})

	cfg, err := svc.ResolveLLMConfig()
	if err != nil {
		t.Fatalf("ResolveLLMConfig: %v", err)
	}
	want := LLMConfig{
		Provider: ProviderOpenAICompatible, APIKey: "sk-local", Model: "qwen3",
		BaseURL: "http://vllm:8000/v1", SearXNGURL: "http://searxng:8080", ToolsEnabled: true,
	}
	if cfg != want {
		t.Fatalf("cfg = %+v, want %+v", cfg, want)
	}

	payload, _ := json.Marshal(cfg)
	for _, field := range []string{`"provider":"openai_compatible"`, `"base_url":"http://vllm:8000/v1"`, `"tools_enabled":true`} {
		if !strings.Contains(string(payload), field) {
			t.Fatalf("agent payload %s missing %s", payload, field)
		}
	}
	if strings.Contains(string(payload), "ollama_url") {
		t.Fatalf("agent payload %s carries ollama_url", payload)
	}
}

func TestResolveLLMConfigOpenAICompatibleRequiresURLAndModel(t *testing.T) {
	svc, db := newTestSettingsService(t)
	db.Create(&models.AppSetting{Key: SettingAIProvider, Value: ProviderOpenAICompatible})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatURL, Value: "http://vllm:8000/v1"})

	if _, err := svc.ResolveLLMConfig(); err == nil || !strings.Contains(err.Error(), "base URL and model are required") {
		t.Fatalf("err = %v, want missing model error", err)
	}
	if got := svc.GetSetting(SettingOpenAICompatToolsEnabled); got != "false" {
		t.Fatalf("tools default = %q, want false", got)
	}
}

func TestOpenAICompatSettingsValidation(t *testing.T) {
	svc, _ := newTestSettingsService(t)

	if err := svc.SetSetting(SettingOpenAICompatURL, "  http://vllm:8000/v1/ "); err != nil {
		t.Fatalf("valid URL rejected: %v", err)
	}
	if got := svc.GetSetting(SettingOpenAICompatURL); got != "http://vllm:8000/v1" {
		t.Fatalf("stored URL = %q, want trimmed", got)
	}
	for _, bad := range []string{"vllm:8000", "ftp://vllm/v1", "http://"} {
		if err := svc.SetSetting(SettingOpenAICompatURL, bad); err == nil {
			t.Fatalf("SetSetting(%q) accepted an invalid URL", bad)
		}
	}
	if err := svc.SetSetting(SettingOpenAICompatURL, ""); err != nil {
		t.Fatalf("clearing the URL was rejected: %v", err)
	}
	if err := svc.SetSetting(SettingOpenAICompatToolsEnabled, "yes"); err != nil {
		t.Fatalf("SetSetting tools: %v", err)
	}
	if got := svc.GetSetting(SettingOpenAICompatToolsEnabled); got != "false" {
		t.Fatalf("non-true tools value stored as %q, want false", got)
	}
}

func TestResolveVisionTargetFollowsProvider(t *testing.T) {
	svc, db := newTestSettingsService(t)
	logger := NewLogger(10)

	db.Create(&models.AppSetting{Key: SettingAIProvider, Value: ProviderAnthropic})
	target := svc.ResolveVisionTarget(0, logger)
	if _, ok := target.Extractor.(*OllamaService); !ok || target.Provider != "Ollama" || target.Model != "llava" {
		t.Fatalf("non-OpenAI provider should keep Ollama extraction, got %+v", target)
	}

	db.Model(&models.AppSetting{}).Where("key = ?", SettingAIProvider).Update("value", ProviderOpenAICompatible)
	db.Create(&models.AppSetting{Key: SettingOpenAICompatURL, Value: "http://vllm:8000/v1"})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatModel, Value: "qwen2.5-vl"})
	db.Create(&models.AppSetting{Key: SettingOpenAICompatAPIKey, Value: "sk-local"})
	target = svc.ResolveVisionTarget(0, logger)
	compat, ok := target.Extractor.(*OpenAICompatService)
	if !ok || target.Model != "qwen2.5-vl" || target.URL != "http://vllm:8000/v1" {
		t.Fatalf("target = %+v, want OpenAI-compatible", target)
	}
	if compat.APIKey != "sk-local" || compat.Client.Timeout.Seconds() != 300 {
		t.Fatalf("client key=%q timeout=%v, want configured key and 300s default", compat.APIKey, compat.Client.Timeout)
	}
}
