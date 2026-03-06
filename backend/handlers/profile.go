package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetProfile(c *gin.Context) {
	var profile models.UserProfile
	result := models.DB.First(&profile)
	if result.Error != nil {
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取用户信息失败"})
			return
		}
		// create default profile
		profile = models.UserProfile{
			Level:          1,
			TotalExp:       0,
			StreakDays:     0,
			LastActiveDate: time.Now().Format("2006-01-02"),
		}
		if err := models.DB.Create(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "初始化用户信息失败"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": profile})
}

type UpdateExpInput struct {
	ExpGain int    `json:"exp_gain"`
	Reason  string `json:"reason"`
}

func UpdateProfile(c *gin.Context) {
	var input UpdateExpInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.ExpGain < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "经验值增量不能为负数"})
		return
	}
	if input.ExpGain > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次经验值增量过大"})
		return
	}

	var profile models.UserProfile
	if err := models.DB.First(&profile).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取用户信息失败"})
			return
		}
		profile = models.UserProfile{Level: 1, TotalExp: 0}
		if err := models.DB.Create(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "初始化用户信息失败"})
			return
		}
	}

	profile.TotalExp += input.ExpGain
	if profile.TotalExp < 0 {
		profile.TotalExp = 0
	}
	profile.Level = calcLevel(profile.TotalExp)

	// update streak
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if profile.LastActiveDate == yesterday {
		profile.StreakDays++
	} else if profile.LastActiveDate != today {
		profile.StreakDays = 1
	}
	profile.LastActiveDate = today

	if err := models.DB.Save(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户信息失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": profile})
}

func calcLevel(totalExp int) int {
	// Every 200 exp = 1 level, max 50
	level := 1
	if totalExp > 0 {
		level = totalExp/200 + 1
	}
	if level > 50 {
		level = 50
	}
	return level
}
