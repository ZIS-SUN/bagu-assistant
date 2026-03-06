package voice

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

const (
	minimaxTTSURL = "https://api.minimax.chat/v1/t2a_v2"
	minimaxASRURL = "https://api.minimax.chat/v1/audio/transcription"
)

type MiniMaxVoice struct {
	APIKey string
}

func NewMiniMaxVoice(apiKey string) *MiniMaxVoice {
	return &MiniMaxVoice{APIKey: apiKey}
}

func (m *MiniMaxVoice) Name() string { return "minimax" }

func (m *MiniMaxVoice) TextToSpeech(text string) ([]byte, error) {
	if m.APIKey == "" {
		return nil, fmt.Errorf("MiniMax API key is empty")
	}
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	body := map[string]interface{}{
		"model":  "speech-02-hd",
		"text":   text,
		"stream": false,
		"voice_setting": map[string]interface{}{
			"voice_id": "male-qn-qingse",
			"speed":    1.0,
			"vol":      1.0,
			"pitch":    0,
		},
		"audio_setting": map[string]interface{}{
			"sample_rate": 32000,
			"bitrate":     128000,
			"format":      "mp3",
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, minimaxTTSURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to MiniMax TTS failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readLimitedBody(resp.Body, maxVoiceResponseBytes)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TTS API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Data struct {
			Audio string `json:"audio"`
		} `json:"data"`
		BaseResp struct {
			StatusCode int    `json:"status_code"`
			StatusMsg  string `json:"status_msg"`
		} `json:"base_resp"`
		ExtraInfo struct {
			AudioFile string `json:"audio_file"`
		} `json:"extra_info"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		if strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "audio/") {
			return respBody, nil
		}
		return nil, fmt.Errorf("TTS parse error: %v", err)
	}

	if result.BaseResp.StatusCode != 0 {
		return nil, fmt.Errorf("TTS error: %s", result.BaseResp.StatusMsg)
	}

	if result.ExtraInfo.AudioFile != "" {
		downloadCtx, downloadCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer downloadCancel()

		req, err := http.NewRequestWithContext(downloadCtx, http.MethodGet, result.ExtraInfo.AudioFile, nil)
		if err != nil {
			return nil, err
		}
		audioResp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			return nil, err
		}
		defer audioResp.Body.Close()
		if audioResp.StatusCode != http.StatusOK {
			body, _ := readLimitedBody(audioResp.Body, maxVoiceResponseBytes)
			return nil, fmt.Errorf("download audio file failed: %d %s", audioResp.StatusCode, string(body))
		}
		return readLimitedBody(audioResp.Body, maxVoiceResponseBytes)
	}

	if result.Data.Audio != "" {
		audioBytes, err := decodeBase64Audio(result.Data.Audio)
		if err != nil {
			return nil, fmt.Errorf("decode TTS audio failed: %w", err)
		}
		return audioBytes, nil
	}

	if strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "audio/") {
		return respBody, nil
	}

	return nil, fmt.Errorf("TTS response does not contain audio data")
}

func (m *MiniMaxVoice) SpeechToText(audioData []byte, filename string) (string, error) {
	if m.APIKey == "" {
		return "", fmt.Errorf("MiniMax API key is empty")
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
	if err := writer.WriteField("model", "speech-01"); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, minimaxASRURL, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+m.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request to MiniMax ASR failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readLimitedBody(resp.Body, maxVoiceResponseBytes)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("ASR API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Text     string `json:"text"`
		BaseResp struct {
			StatusCode int    `json:"status_code"`
			StatusMsg  string `json:"status_msg"`
		} `json:"base_resp"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("ASR parse error: %v", err)
	}

	if result.BaseResp.StatusCode != 0 {
		return "", fmt.Errorf("ASR error: %s", result.BaseResp.StatusMsg)
	}

	return result.Text, nil
}

func decodeBase64Audio(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, fmt.Errorf("empty audio content")
	}

	// Handle possible data URI prefixes, e.g. data:audio/mpeg;base64,<...>
	if idx := strings.Index(s, ","); idx > 0 && strings.Contains(strings.ToLower(s[:idx]), "base64") {
		s = s[idx+1:]
	}

	if decoded, err := base64.StdEncoding.DecodeString(s); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return decoded, nil
	}
	return nil, fmt.Errorf("invalid base64 audio payload")
}
