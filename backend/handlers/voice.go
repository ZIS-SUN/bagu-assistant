package handlers

import (
	"bagu-assistant/backend/services/voice"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TTSRequest struct {
	Text string `json:"text" binding:"required"`
}

func VoiceTTS(c *gin.Context) {
	var req TTSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := voice.GetTTSProvider()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	audioData, err := provider.TextToSpeech(req.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "语音合成失败: " + err.Error()})
		return
	}

	c.Data(http.StatusOK, "audio/mpeg", audioData)
}

func VoiceSTT(c *gin.Context) {
	provider, err := voice.GetSTTProvider()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请上传音频文件"})
		return
	}
	defer file.Close()

	audioData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取音频失败"})
		return
	}

	text, err := provider.SpeechToText(audioData, header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "语音识别失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"text": text})
}
