package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetAchievements(c *gin.Context) {
	var achievements []models.Achievement
	if err := models.DB.Order("id ASC").Find(&achievements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取成就失败"})
		return
	}
	if achievements == nil {
		achievements = []models.Achievement{}
	}
	c.JSON(http.StatusOK, gin.H{"data": achievements})
}

func UnlockAchievement(c *gin.Context) {
	id := c.Param("id")
	var ach models.Achievement
	if err := models.DB.First(&ach, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "成就不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取成就失败"})
		return
	}

	if ach.UnlockedAt != nil {
		c.JSON(http.StatusOK, gin.H{"data": ach, "message": "成就已解锁"})
		return
	}

	now := time.Now()
	ach.UnlockedAt = &now
	if err := models.DB.Save(&ach).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解锁成就失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ach, "message": "成就解锁成功"})
}

func SeedAchievements() {
	achievements := []models.Achievement{
		{BadgeName: "初来乍到", BadgeDesc: "完成第一道题", BadgeIcon: "🎯", Rarity: "普通", Condition: "first_question"},
		{BadgeName: "持之以恒", BadgeDesc: "连续打卡30天", BadgeIcon: "🔥", Rarity: "稀有", Condition: "streak_30"},
		{BadgeName: "百题斩", BadgeDesc: "累计学习100题", BadgeIcon: "⚔️", Rarity: "普通", Condition: "total_100"},
		{BadgeName: "千题王", BadgeDesc: "累计学习1000题", BadgeIcon: "👑", Rarity: "史诗", Condition: "total_1000"},
		{BadgeName: "满分达人", BadgeDesc: "AI批改获得100分", BadgeIcon: "💯", Rarity: "稀有", Condition: "perfect_score"},
		{BadgeName: "速度之星", BadgeDesc: "10分钟内完成20道闪卡", BadgeIcon: "⚡", Rarity: "稀有", Condition: "speed_20"},
		{BadgeName: "知识富翁", BadgeDesc: "题库超过500题", BadgeIcon: "📚", Rarity: "稀有", Condition: "bank_500"},
		{BadgeName: "全知全能", BadgeDesc: "所有分类掌握率>80%", BadgeIcon: "🌟", Rarity: "传说", Condition: "all_mastery_80"},
		{BadgeName: "不屈不挠", BadgeDesc: "同一道题复习10次以上", BadgeIcon: "💪", Rarity: "史诗", Condition: "review_10_same"},
		{BadgeName: "面霸候选人", BadgeDesc: "模拟面试获得A级评价", BadgeIcon: "🏆", Rarity: "传说", Condition: "interview_a"},
	}

	for _, ach := range achievements {
		if err := models.DB.Where("badge_name = ?", ach.BadgeName).FirstOrCreate(&ach).Error; err != nil {
			log.Printf("seed achievement failed (%s): %v", ach.BadgeName, err)
		}
	}
}
