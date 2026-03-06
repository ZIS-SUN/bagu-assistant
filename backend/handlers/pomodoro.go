package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func StartPomodoro(c *gin.Context) {
	var input struct {
		DurationMinutes int `json:"duration_minutes" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.DurationMinutes <= 0 || input.DurationMinutes > 180 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "番茄钟时长需在 1-180 分钟之间"})
		return
	}

	record := models.PomodoroRecord{
		DurationMinutes: input.DurationMinutes,
		StartedAt:       time.Now(),
	}
	if err := models.DB.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建番茄钟失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": record})
}

func CompletePomodoro(c *gin.Context) {
	id := c.Param("id")
	now := time.Now()
	result := models.DB.Model(&models.PomodoroRecord{}).Where("id = ? AND completed = ?", id, false).Updates(map[string]interface{}{
		"completed": true,
		"ended_at":  now,
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新番茄钟失败"})
		return
	}
	if result.RowsAffected == 0 {
		var existing models.PomodoroRecord
		if err := models.DB.First(&existing, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"error": "该番茄钟已完成"})
		return
	}

	// Award EXP for completing a pomodoro session
	expReward := 10
	var profile models.UserProfile
	if err := models.DB.First(&profile).Error; err == nil {
		profile.TotalExp += expReward
		profile.Level = calcLevel(profile.TotalExp)
		if err := models.DB.Save(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户经验失败"})
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取用户信息失败"})
		return
	}

	// Sync today's pomodoro challenge progress.
	today := now.Format("2006-01-02")
	dayStart, dayEnd := dayBounds(now)
	var todayCompleted int64
	if err := models.DB.Model(&models.PomodoroRecord{}).
		Where("completed = ? AND started_at >= ? AND started_at < ?", true, dayStart, dayEnd).
		Count(&todayCompleted).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计番茄钟数据失败"})
		return
	}

	var challenges []models.DailyChallenge
	if err := models.DB.Where("date = ? AND challenge_type = ?", today, "pomodoro").Find(&challenges).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取挑战数据失败"})
		return
	}
	for i := range challenges {
		ch := &challenges[i]
		wasCompleted := ch.Completed
		ch.Progress = int(todayCompleted)
		if ch.Progress >= ch.Target {
			ch.Completed = true
		}
		if err := models.DB.Save(ch).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新挑战进度失败"})
			return
		}
		// Award EXP when a challenge is newly completed
		if ch.Completed && !wasCompleted && ch.RewardExp > 0 {
			if err := models.DB.First(&profile).Error; err == nil {
				profile.TotalExp += ch.RewardExp
				profile.Level = calcLevel(profile.TotalExp)
				if err := models.DB.Save(&profile).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "发放挑战奖励失败"})
					return
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "番茄钟完成", "exp_gained": expReward})
}

func GetPomodoroStats(c *gin.Context) {
	now := time.Now()
	dayStart, dayEnd := dayBounds(now)

	var todayCount int64
	if err := models.DB.Model(&models.PomodoroRecord{}).
		Where("completed = ? AND started_at >= ? AND started_at < ?", true, dayStart, dayEnd).
		Count(&todayCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取今日统计失败"})
		return
	}

	var totalCount int64
	if err := models.DB.Model(&models.PomodoroRecord{}).
		Where("completed = ?", true).
		Count(&totalCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取累计统计失败"})
		return
	}

	var totalMinutes int64
	if err := models.DB.Model(&models.PomodoroRecord{}).
		Where("completed = ?", true).
		Select("IFNULL(SUM(duration_minutes), 0)").
		Scan(&totalMinutes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取专注时长失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"today_count":   todayCount,
		"total_count":   totalCount,
		"total_minutes": totalMinutes,
	})
}
