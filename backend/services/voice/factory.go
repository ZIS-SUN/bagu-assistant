package voice

import (
	"bagu-assistant/backend/config"
	"bagu-assistant/backend/models"
	"bagu-assistant/backend/services/llm"
	"fmt"
	"strings"
)

// GetTTSProvider returns the configured TTS provider.
func GetTTSProvider() (VoiceProvider, error) {
	return getVoiceProvider("voice_tts")
}

// GetSTTProvider returns the configured STT provider.
func GetSTTProvider() (VoiceProvider, error) {
	return getVoiceProvider("voice_stt")
}

func getVoiceProvider(scene string) (VoiceProvider, error) {
	var cfg models.LLMConfig

	err := models.DB.Where("scene = ? AND is_default = ?", scene, true).First(&cfg).Error
	if err == nil && cfg.APIKeyEncrypt != "" {
		return buildVoiceProvider(cfg)
	}

	// Fallback: legacy minimax_api_key
	return legacyMiniMaxVoice()
}

func buildVoiceProvider(cfg models.LLMConfig) (VoiceProvider, error) {
	if err := llm.ValidateBaseURL(cfg.Provider, cfg.BaseURL); err != nil {
		return nil, err
	}

	apiKey, err := llm.Decrypt(cfg.APIKeyEncrypt, config.AppConfig.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt API key: %w", err)
	}

	switch cfg.Provider {
	case "minimax":
		return NewMiniMaxVoice(apiKey), nil
	case "openai", "custom":
		// ModelName may encode "tts_model|stt_model" or be a single model for both
		ttsModel, sttModel := splitVoiceModels(cfg.ModelName, cfg.Scene)
		return NewOpenAIVoice(apiKey, cfg.BaseURL, ttsModel, sttModel), nil
	default:
		return nil, fmt.Errorf("unsupported voice provider: %s", cfg.Provider)
	}
}

// splitVoiceModels splits a ModelName like "tts_model|stt_model" or infers from scene.
func splitVoiceModels(modelName, scene string) (tts, stt string) {
	parts := strings.SplitN(modelName, "|", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	// Single model: assign by scene
	if scene == "voice_stt" {
		return "", modelName
	}
	return modelName, ""
}

func legacyMiniMaxVoice() (VoiceProvider, error) {
	var setting models.UserSetting
	if err := models.DB.Where("setting_key = ?", "minimax_api_key").First(&setting).Error; err != nil {
		return nil, fmt.Errorf("未配置语音服务，请在设置中添加语音配置")
	}
	if setting.SettingValue == "" {
		return nil, fmt.Errorf("未配置语音服务，请在设置中添加语音配置")
	}
	return NewMiniMaxVoice(setting.SettingValue), nil
}
