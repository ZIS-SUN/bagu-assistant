package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func isSensitiveSettingKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(k, "api_key") ||
		strings.Contains(k, "apikey") ||
		strings.Contains(k, "token") ||
		strings.Contains(k, "secret") ||
		strings.Contains(k, "password")
}

func maskSecret(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if len(v) <= 4 {
		return "****"
	}
	return strings.Repeat("*", len(v)-4) + v[len(v)-4:]
}

func GetSettings(c *gin.Context) {
	var settings []models.UserSetting
	if err := models.DB.Find(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取设置失败"})
		return
	}

	result := make(map[string]string)
	for _, s := range settings {
		if isSensitiveSettingKey(s.SettingKey) {
			result[s.SettingKey] = maskSecret(s.SettingValue)
			continue
		}
		result[s.SettingKey] = s.SettingValue
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func UpdateSettings(c *gin.Context) {
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Whitelist allowed setting keys
	allowed := map[string]bool{
		"theme": true, "daily_goal": true, "sound_enabled": true,
		"vibration_enabled": true,
		"font_size":         true, "language": true, "default_mode": true,
	}

	for key, raw := range input {
		if !allowed[key] {
			continue
		}
		if isSensitiveSettingKey(key) {
			continue
		}

		if raw == nil {
			continue
		}

		value := strings.TrimSpace(fmt.Sprint(raw))
		if value == "" {
			continue
		}

		switch key {
		case "theme":
			if value != "light" && value != "dark" && value != "system" {
				continue
			}
		case "default_mode":
			if value != "flashcard" && value != "writing" && value != "oral" {
				continue
			}
		case "sound_enabled", "vibration_enabled":
			if value != "true" && value != "false" {
				continue
			}
		case "daily_goal":
			g, err := strconv.Atoi(value)
			if err != nil || g < 1 || g > 200 {
				continue
			}
			value = strconv.Itoa(g)
		}

		if err := models.DB.Where("setting_key = ?", key).
			Assign(models.UserSetting{SettingValue: value}).
			FirstOrCreate(&models.UserSetting{SettingKey: key}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存设置失败"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "设置已保存"})
}

func ExportData(c *gin.Context) {
	var questions []models.Question
	if err := models.DB.Preload("Category").Find(&questions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取题库数据失败"})
		return
	}

	var records []models.LearningRecord
	if err := models.DB.Order("reviewed_at DESC").Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取学习记录失败"})
		return
	}

	var categories []models.Category
	if err := models.DB.Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类数据失败"})
		return
	}

	var articles []models.KnowledgeArticle
	if err := models.DB.Find(&articles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取知识文章失败"})
		return
	}

	var wrongQuestions []models.WrongQuestion
	if err := models.DB.Find(&wrongQuestions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取错题数据失败"})
		return
	}

	var profile models.UserProfile
	if err := models.DB.First(&profile).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取用户信息失败"})
		return
	}

	var achievements []models.Achievement
	if err := models.DB.Find(&achievements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取成就数据失败"})
		return
	}

	var pomodoroRecords []models.PomodoroRecord
	if err := models.DB.Find(&pomodoroRecords).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取番茄钟数据失败"})
		return
	}

	var allSettings []models.UserSetting
	if err := models.DB.Find(&allSettings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取设置数据失败"})
		return
	}
	safeSettings := make([]models.UserSetting, 0, len(allSettings))
	for _, s := range allSettings {
		if isSensitiveSettingKey(s.SettingKey) {
			continue
		}
		safeSettings = append(safeSettings, s)
	}

	c.JSON(http.StatusOK, gin.H{
		"questions":          questions,
		"learning_records":   records,
		"categories":         categories,
		"knowledge_articles": articles,
		"wrong_questions":    wrongQuestions,
		"user_profile":       profile,
		"achievements":       achievements,
		"pomodoro_records":   pomodoroRecords,
		"settings":           safeSettings,
		"exported_at":        time.Now().Format("2006-01-02 15:04:05"),
	})
}

func ClearData(c *gin.Context) {
	// Clear learning data but keep settings, LLM configs, categories, questions, and articles
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM learning_records").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM chat_messages").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM chat_sessions").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM wrong_questions").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM pomodoro_records").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM daily_challenges").Error; err != nil {
			return err
		}

		// Reset question mastery
		if err := tx.Model(&models.Question{}).Where("1=1").Updates(map[string]interface{}{
			"mastery_level": 0, "review_count": 0, "review_interval": 0,
			"ease_factor": 2.5, "next_review_at": nil,
		}).Error; err != nil {
			return err
		}

		// Reset profile
		if err := tx.Model(&models.UserProfile{}).Where("1=1").Updates(map[string]interface{}{
			"level": 1, "total_exp": 0, "streak_days": 0, "last_active_date": "",
		}).Error; err != nil {
			return err
		}

		// Reset achievements
		if err := tx.Model(&models.Achievement{}).Where("1=1").Update("unlocked_at", nil).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空数据失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "数据已清除"})
}
