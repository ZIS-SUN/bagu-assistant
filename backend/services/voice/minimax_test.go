package voice

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestDecodeBase64Audio(t *testing.T) {
	original := []byte{0x01, 0x02, 0x03, 0x04}
	encoded := base64.StdEncoding.EncodeToString(original)

	decoded, err := decodeBase64Audio(encoded)
	if err != nil {
		t.Fatalf("decodeBase64Audio returned error: %v", err)
	}
	if !bytes.Equal(decoded, original) {
		t.Fatalf("decoded bytes mismatch, got=%v want=%v", decoded, original)
	}
}

func TestDecodeBase64AudioDataURI(t *testing.T) {
	original := []byte("mp3-binary")
	encoded := base64.StdEncoding.EncodeToString(original)
	dataURI := "data:audio/mpeg;base64," + encoded

	decoded, err := decodeBase64Audio(dataURI)
	if err != nil {
		t.Fatalf("decodeBase64Audio returned error for data URI: %v", err)
	}
	if !bytes.Equal(decoded, original) {
		t.Fatalf("decoded bytes mismatch, got=%v want=%v", decoded, original)
	}
}

func TestDecodeBase64AudioInvalid(t *testing.T) {
	_, err := decodeBase64Audio("not-base64")
	if err == nil {
		t.Fatal("expected error for invalid base64 payload")
	}
}

