package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

const (
	maxVoiceResponseBytes = 32 << 20 // 32 MiB
)

type OpenAIVoice struct {
	APIKey   string
	BaseURL  string
	TTSModel string
	STTModel string
}

func NewOpenAIVoice(apiKey, baseURL, ttsModel, sttModel string) *OpenAIVoice {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if ttsModel == "" {
		ttsModel = "tts-1"
	}
	if sttModel == "" {
		sttModel = "whisper-1"
	}
	return &OpenAIVoice{APIKey: apiKey, BaseURL: baseURL, TTSModel: ttsModel, STTModel: sttModel}
}

func (o *OpenAIVoice) Name() string { return "openai" }

func (o *OpenAIVoice) TextToSpeech(text string) ([]byte, error) {
	if o.APIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is empty")
	}
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	voice := "alloy"
	if strings.Contains(o.TTSModel, "fish-speech") {
		voice = o.TTSModel + ":alex"
	} else if strings.Contains(o.TTSModel, "CosyVoice") || strings.Contains(o.TTSModel, "cosyvoice") {
		voice = "中文女"
	}

	body := map[string]interface{}{
		"model":           o.TTSModel,
		"input":           text,
		"voice":           voice,
		"response_format": "mp3",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/audio/speech", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to OpenAI TTS failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readLimitedBody(resp.Body, maxVoiceResponseBytes)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OpenAI TTS error %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

func (o *OpenAIVoice) SpeechToText(audioData []byte, filename string) (string, error) {
	if o.APIKey == "" {
		return "", fmt.Errorf("OpenAI API key is empty")
	}
	if len(audioData) == 0 {
		return "", fmt.Errorf("audio data cannot be empty")
	}
	if strings.TrimSpace(filename) == "" {
		filename = "audio.wav"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audioData); err != nil {
		return "", err
	}
	if err := writer.WriteField("model", o.STTModel); err != nil {
		return "", err
	}
	if err := writer.WriteField("language", "zh"); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/audio/transcriptions", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+o.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request to OpenAI STT failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readLimitedBody(resp.Body, maxVoiceResponseBytes)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Whisper API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("Whisper parse error: %v", err)
	}

	return result.Text, nil
}

func readLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("response body exceeds %d bytes", limit)
	}
	return body, nil
}
