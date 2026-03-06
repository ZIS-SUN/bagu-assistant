package handlers

import (
	"bagu-assistant/backend/config"
	"bagu-assistant/backend/models"
	llm "bagu-assistant/backend/services/llm"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type LLMConfigRequest struct {
	Provider    string `json:"provider" binding:"required"`
	APIKey      string `json:"api_key"`
	ModelName   string `json:"model_name" binding:"required"`
	Scene       string `json:"scene" binding:"required"`
	IsDefault   bool   `json:"is_default"`
	BaseURL     string `json:"base_url"`
	DisplayName string `json:"display_name"`
}

func GetLLMConfigs(c *gin.Context) {
	var configs []models.LLMConfig
	models.DB.Order("created_at DESC").Find(&configs)

	// Mask API keys - show only last 4 chars
	type ConfigResponse struct {
		models.LLMConfig
		APIKeyMasked string `json:"api_key_masked"`
	}

	var result []ConfigResponse
	for _, cfg := range configs {
		masked := ""
		if cfg.APIKeyEncrypt != "" {
			decrypted, err := llm.Decrypt(cfg.APIKeyEncrypt, config.AppConfig.EncryptionKey)
			if err == nil && len(decrypted) > 4 {
				masked = strings.Repeat("*", len(decrypted)-4) + decrypted[len(decrypted)-4:]
			} else if err == nil {
				masked = "****"
			}
		}
		result = append(result, ConfigResponse{
			LLMConfig:    cfg,
			APIKeyMasked: masked,
		})
	}

	if result == nil {
		result = []ConfigResponse{}
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func CreateLLMConfig(c *gin.Context) {
	var req LLMConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if err := llm.ValidateBaseURL(req.Provider, req.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var encrypted string
	if req.APIKey != "" {
		var err error
		encrypted, err = llm.Encrypt(req.APIKey, config.AppConfig.EncryptionKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "加密 API Key 失败"})
			return
		}
	}

	// If setting as default, unset other defaults for the same scene
	if req.IsDefault {
		models.DB.Model(&models.LLMConfig{}).Where("scene = ? AND is_default = ?", req.Scene, true).
			Update("is_default", false)
	}

	cfg := models.LLMConfig{
		Provider:      req.Provider,
		APIKeyEncrypt: encrypted,
		ModelName:     req.ModelName,
		Scene:         req.Scene,
		IsDefault:     req.IsDefault,
		BaseURL:       req.BaseURL,
		DisplayName:   req.DisplayName,
	}
	if err := models.DB.Create(&cfg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建配置失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": cfg})
}

func UpdateLLMConfig(c *gin.Context) {
	id := c.Param("id")
	var existing models.LLMConfig
	if err := models.DB.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "配置不存在"})
		return
	}

	var req LLMConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if err := llm.ValidateBaseURL(req.Provider, req.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If API key is provided, encrypt it; otherwise keep existing
	if req.APIKey != "" {
		encrypted, err := llm.Encrypt(req.APIKey, config.AppConfig.EncryptionKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "加密 API Key 失败"})
			return
		}
		existing.APIKeyEncrypt = encrypted
	}

	if req.IsDefault {
		models.DB.Model(&models.LLMConfig{}).Where("scene = ? AND is_default = ? AND id != ?", req.Scene, true, existing.ID).
			Update("is_default", false)
	}

	existing.Provider = req.Provider
	existing.ModelName = req.ModelName
	existing.Scene = req.Scene
	existing.IsDefault = req.IsDefault
	existing.BaseURL = req.BaseURL
	existing.DisplayName = req.DisplayName

	if err := models.DB.Save(&existing).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新配置失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func DeleteLLMConfig(c *gin.Context) {
	id := c.Param("id")
	result := models.DB.Delete(&models.LLMConfig{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "配置不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

type TestLLMRequest struct {
	Provider string `json:"provider" binding:"required"`
	APIKey   string `json:"api_key" binding:"required"`
	Model    string `json:"model" binding:"required"`
	BaseURL  string `json:"base_url"`
}

func TestLLMConfig(c *gin.Context) {
	var req TestLLMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if err := llm.ValidateBaseURL(req.Provider, req.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.BuildProviderFromConfig(req.Provider, req.APIKey, req.Model, req.BaseURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	messages := []llm.Message{
		{Role: "user", Content: "请回复 OK"},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "reply": reply})
}
