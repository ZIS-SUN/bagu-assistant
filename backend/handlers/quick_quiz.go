package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetQuickQuiz returns a single best question for flash practice.
// Priority: overdue review > wrong book > weak category unlearned > random unlearned.
func GetQuickQuiz(c *gin.Context) {
	var q models.Question
	now := time.Now()

	// 1. Overdue review
	if err := models.DB.Preload("Category").
		Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
		Order("next_review_at ASC").
		First(&q).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{"data": q, "reason": "即将遗忘，需要复习"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取待复习题目失败"})
		return
	}

	// 2. Wrong book question
	var wq models.WrongQuestion
	if err := models.DB.Where("resolved_at IS NULL").
		Order("last_score ASC").First(&wq).Error; err == nil {
		if err := models.DB.Preload("Category").First(&q, wq.QuestionID).Error; err == nil {
			c.JSON(http.StatusOK, gin.H{"data": q, "reason": "错题重练"})
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取错题关联题目失败"})
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取错题失败"})
		return
	}

	// 3. Weak category unlearned
	type WeakCat struct {
		CategoryID uint
	}
	var weakCat WeakCat
	if err := models.DB.Raw(`
		SELECT q.category_id
		FROM questions q
		GROUP BY q.category_id
		HAVING COUNT(q.id) >= 3
		ORDER BY IFNULL(SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q.id), 0) ASC
		LIMIT 1
	`).Scan(&weakCat).Error; err == nil && weakCat.CategoryID > 0 {
		if err := models.DB.Preload("Category").
			Where("mastery_level = 0 AND category_id = ?", weakCat.CategoryID).
			Order("difficulty ASC").
			First(&q).Error; err == nil {
			c.JSON(http.StatusOK, gin.H{"data": q, "reason": "薄弱分类新题"})
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取薄弱分类题目失败"})
			return
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "分析薄弱分类失败"})
		return
	}

	// 4. Random unlearned
	var count int64
	if err := models.DB.Model(&models.Question{}).Where("mastery_level = 0").Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计新题数量失败"})
		return
	}
	if count > 0 {
		offset := rand.Intn(int(count))
		if err := models.DB.Preload("Category").
			Where("mastery_level = 0").
			Offset(offset).Limit(1).
			First(&q).Error; err == nil {
			c.JSON(http.StatusOK, gin.H{"data": q, "reason": "新题学习"})
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取新题失败"})
			return
		}
	}

	// 5. Random any question
	if err := models.DB.Model(&models.Question{}).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计题目数量失败"})
		return
	}
	if count == 0 {
		c.JSON(http.StatusOK, gin.H{"data": nil, "reason": "题库为空"})
		return
	}
	offset := rand.Intn(int(count))
	if err := models.DB.Preload("Category").Offset(offset).Limit(1).First(&q).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取随机题目失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": q, "reason": "随机练习"})
}

// GetSmartDailyGoal suggests an adaptive daily learning goal
func GetSmartDailyGoal(c *gin.Context) {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -7)
	monthStart := now.AddDate(0, 0, -30)

	// Recent 7-day average
	var weekTotal int64
	if err := models.DB.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ?", weekStart).
		Count(&weekTotal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计近7天学习数据失败"})
		return
	}
	weekAvg := float64(weekTotal) / 7.0

	// Recent 30-day average
	var monthTotal int64
	if err := models.DB.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ?", monthStart).
		Count(&monthTotal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计近30天学习数据失败"})
		return
	}
	monthAvg := float64(monthTotal) / 30.0

	// Pending review count
	var dueCount int64
	if err := models.DB.Model(&models.Question{}).
		Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
		Count(&dueCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计待复习题失败"})
		return
	}

	// Pending wrong questions
	var wrongCount int64
	if err := models.DB.Model(&models.WrongQuestion{}).Where("resolved_at IS NULL").Count(&wrongCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计错题数量失败"})
		return
	}

	// Is today a weekday?
	isWeekend := now.Weekday() == time.Saturday || now.Weekday() == time.Sunday

	// Calculate suggested goal
	baseGoal := weekAvg
	if baseGoal < 5 {
		baseGoal = 10
	}

	// Adjust for weekday/weekend
	if isWeekend {
		baseGoal *= 1.3
	} else {
		baseGoal *= 0.9
	}

	// Add review urgency
	if dueCount > 10 {
		baseGoal += float64(dueCount) * 0.3
	}

	// Cap
	suggested := int(baseGoal)
	if suggested < 5 {
		suggested = 5
	}
	if suggested > 100 {
		suggested = 100
	}

	// Consecutive days below goal → lower it
	var recentDaysBelowGoal int
	for i := 1; i <= 3; i++ {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		dayStart, dayEnd, err := dayBoundsFromDateString(date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "统计近期学习完成情况失败"})
			return
		}
		var cnt int64
		if err := models.DB.Model(&models.LearningRecord{}).
			Where("reviewed_at >= ? AND reviewed_at < ?", dayStart, dayEnd).Count(&cnt).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "统计近期学习完成情况失败"})
			return
		}
		if cnt < int64(suggested) && cnt > 0 {
			recentDaysBelowGoal++
		}
	}
	if recentDaysBelowGoal >= 2 {
		suggested = int(float64(suggested) * 0.8)
		if suggested < 5 {
			suggested = 5
		}
	}

	// Build reason
	reason := "根据你的学习节奏智能调整"
	if recentDaysBelowGoal >= 2 {
		reason = "近期完成率偏低，适当降低目标"
	} else if dueCount > 10 {
		reason = "待复习题较多，建议多学一些"
	} else if isWeekend {
		reason = "周末时间充裕，可以多学一点"
	}

	c.JSON(http.StatusOK, gin.H{
		"suggested_goal": suggested,
		"reason":         reason,
		"week_avg":       int(weekAvg),
		"month_avg":      int(monthAvg),
		"due_count":      dueCount,
		"wrong_count":    wrongCount,
	})
}
