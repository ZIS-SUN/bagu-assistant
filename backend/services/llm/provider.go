package llm

import "io"

// Message represents a chat message for LLM providers
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// StreamWriter receives incremental content chunks during streaming
type StreamWriter interface {
	io.Writer
	Flush()
}

// Provider is the interface all LLM providers must implement
type Provider interface {
	Chat(messages []Message) (string, error)
	ChatStream(messages []Message, w StreamWriter) error
	Name() string
}
