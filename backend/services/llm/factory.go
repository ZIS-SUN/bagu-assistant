package llm

import (
	"bagu-assistant/backend/config"
	"bagu-assistant/backend/models"
	"fmt"
)

// GetProvider returns the appropriate LLM provider for the given scene.
// Lookup order: scene-specific default → any default → legacy minimax_api_key
func GetProvider(scene string) (Provider, error) {
	var cfg models.LLMConfig

	// 1. Look for scene-specific default config
	err := models.DB.Where("scene = ? AND is_default = ?", scene, true).First(&cfg).Error
	if err != nil {
		// 2. Fallback: any default config
		err = models.DB.Where("is_default = ?", true).First(&cfg).Error
	}

	if err == nil {
		// If the config has an encrypted API key, use it; otherwise fall through
		// to legacy provider (handles seed migration placeholder configs)
		if cfg.APIKeyEncrypt != "" {
			return buildProvider(cfg)
		}
	}

	// 3. Last resort: legacy minimax_api_key from user_settings
	return legacyMiniMaxProvider()
}

func buildProvider(cfg models.LLMConfig) (Provider, error) {
	if err := ValidateBaseURL(cfg.Provider, cfg.BaseURL); err != nil {
		return nil, err
	}

	apiKey, err := Decrypt(cfg.APIKeyEncrypt, config.AppConfig.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt API key: %w", err)
	}

	switch cfg.Provider {
	case "minimax":
		return NewMiniMax(apiKey, cfg.ModelName), nil
	case "openai", "deepseek", "qwen", "custom":
		return NewOpenAI(apiKey, cfg.ModelName, cfg.BaseURL), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", cfg.Provider)
	}
}

func legacyMiniMaxProvider() (Provider, error) {
	var setting models.UserSetting
	if err := models.DB.Where("setting_key = ?", "minimax_api_key").First(&setting).Error; err != nil {
		return nil, fmt.Errorf("未配置任何 AI 模型，请在设置中添加模型配置")
	}
	if setting.SettingValue == "" {
		return nil, fmt.Errorf("未配置任何 AI 模型，请在设置中添加模型配置")
	}
	return NewMiniMax(setting.SettingValue, ""), nil
}

// BuildProviderFromConfig creates a Provider from raw config values (for testing connectivity)
func BuildProviderFromConfig(provider, apiKey, model, baseURL string) (Provider, error) {
	if err := ValidateBaseURL(provider, baseURL); err != nil {
		return nil, err
	}

	switch provider {
	case "minimax":
		return NewMiniMax(apiKey, model), nil
	case "openai", "deepseek", "qwen", "custom":
		return NewOpenAI(apiKey, model, baseURL), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}
