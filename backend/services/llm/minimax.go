package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// MiniMaxProvider implements Provider for MiniMax API
type MiniMaxProvider struct {
	APIKey string
	Model  string
}

func NewMiniMax(apiKey, model string) *MiniMaxProvider {
	if model == "" {
		model = "MiniMax-Text-01"
	}
	return &MiniMaxProvider{APIKey: apiKey, Model: model}
}

func (p *MiniMaxProvider) Name() string { return "minimax" }

func (p *MiniMaxProvider) Chat(messages []Message) (string, error) {
	if p.APIKey == "" {
		return "", fmt.Errorf("MiniMax API key is empty")
	}
	if len(messages) == 0 {
		return "", fmt.Errorf("messages cannot be empty")
	}

	url := "https://api.minimax.chat/v1/text/chatcompletion_v2"

	body := map[string]interface{}{
		"model":    p.Model,
		"messages": messages,
		"stream":   false,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request to MiniMax failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readLimitedBody(resp.Body, maxLLMResponseBytes)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("MiniMax API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		BaseResp struct {
			StatusCode int    `json:"status_code"`
			StatusMsg  string `json:"status_msg"`
		} `json:"base_resp"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %s", string(respBody))
	}

	if result.BaseResp.StatusCode != 0 {
		return "", fmt.Errorf("MiniMax error: %s", result.BaseResp.StatusMsg)
	}

	if len(result.Choices) > 0 {
		return result.Choices[0].Message.Content, nil
	}
	return "", fmt.Errorf("no response from MiniMax")
}

func (p *MiniMaxProvider) ChatStream(messages []Message, w StreamWriter) error {
	if p.APIKey == "" {
		return fmt.Errorf("MiniMax API key is empty")
	}
	if len(messages) == 0 {
		return fmt.Errorf("messages cannot be empty")
	}
	if w == nil {
		return fmt.Errorf("stream writer is nil")
	}

	url := "https://api.minimax.chat/v1/text/chatcompletion_v2"

	body := map[string]interface{}{
		"model":    p.Model,
		"messages": messages,
		"stream":   true,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request to MiniMax stream failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := readLimitedBody(resp.Body, maxLLMResponseBytes)
		return fmt.Errorf("MiniMax API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, scannerInitBufSize), maxLLMStreamLineLen)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			if _, err := w.Write([]byte(chunk.Choices[0].Delta.Content)); err != nil {
				return fmt.Errorf("failed to write stream chunk: %w", err)
			}
			w.Flush()
		}
	}
	return scanner.Err()
}
