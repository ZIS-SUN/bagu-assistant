package voice

// VoiceProvider abstracts TTS and STT operations.
type VoiceProvider interface {
	TextToSpeech(text string) ([]byte, error)
	SpeechToText(audioData []byte, filename string) (string, error)
	Name() string
}
