package handlers

import (
	"bagu-assistant/backend/models"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateSprintRequest struct {
	Title     string `json:"title" binding:"required"`
	Direction string `json:"direction"`
	ExamDate  string `json:"exam_date" binding:"required"`
	DailyGoal int    `json:"daily_goal"`
}

func CreateSprint(c *gin.Context) {
	var req CreateSprintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	examDate, err := time.Parse("2006-01-02", req.ExamDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "日期格式错误，请使用 YYYY-MM-DD"})
		return
	}

	daysLeft := int(math.Ceil(examDate.Sub(time.Now()).Hours() / 24))
	if daysLeft < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "面试日期必须在今天之后"})
		return
	}
	if daysLeft > 30 {
		daysLeft = 30
	}

	dailyGoal := req.DailyGoal
	if dailyGoal < 5 {
		dailyGoal = 20
	}

	plan := models.SprintPlan{
		Title:     req.Title,
		Direction: req.Direction,
		ExamDate:  req.ExamDate,
		DailyGoal: dailyGoal,
		IsActive:  true,
	}
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		// Deactivate existing sprints
		if err := tx.Model(&models.SprintPlan{}).Where("is_active = true").Update("is_active", false).Error; err != nil {
			return err
		}
		if err := tx.Create(&plan).Error; err != nil {
			return err
		}

		// Generate day-by-day plan
		for i := 0; i < daysLeft; i++ {
			date := time.Now().AddDate(0, 0, i).Format("2006-01-02")
			focus := generateDayFocus(i, daysLeft)
			targetCount := dailyGoal

			// Last day: lighter load for mental prep
			if i == daysLeft-1 {
				targetCount = dailyGoal / 2
				if targetCount < 5 {
					targetCount = 5
				}
			}

			day := models.SprintDay{
				SprintID:    plan.ID,
				DayNumber:   i + 1,
				Date:        date,
				Focus:       focus,
				TargetCount: targetCount,
			}
			if err := tx.Create(&day).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建冲刺计划失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": plan, "days_left": daysLeft})
}

func generateDayFocus(dayIdx, totalDays int) string {
	progress := float64(dayIdx) / float64(totalDays)
	switch {
	case progress < 0.3:
		return "高频考题扫盲 + 薄弱知识点攻克"
	case progress < 0.6:
		return "重点分类深度练习 + 模拟面试"
	case progress < 0.85:
		return "错题复习 + 费曼查漏补缺"
	default:
		return "全真模拟 + 轻量复习"
	}
}

func GetActiveSprint(c *gin.Context) {
	var plan models.SprintPlan
	if err := models.DB.Where("is_active = true").First(&plan).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"data": nil})
		return
	}

	var days []models.SprintDay
	if err := models.DB.Where("sprint_id = ?", plan.ID).Order("day_number ASC").Find(&days).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取冲刺日程失败"})
		return
	}
	if days == nil {
		days = []models.SprintDay{}
	}

	examDate, _ := time.Parse("2006-01-02", plan.ExamDate)
	daysLeft := int(math.Ceil(examDate.Sub(time.Now()).Hours() / 24))
	if daysLeft < 0 {
		daysLeft = 0
	}

	// Today's progress
	today := time.Now().Format("2006-01-02")
	var todayDay *models.SprintDay
	for i := range days {
		if days[i].Date == today {
			todayDay = &days[i]
			break
		}
	}

	// Update today's done count from actual records
	if todayDay != nil {
		dayStart, dayEnd := dayBounds(time.Now())
		var todayCount int64
		if err := models.DB.Model(&models.LearningRecord{}).
			Where("reviewed_at >= ? AND reviewed_at < ?", dayStart, dayEnd).
			Count(&todayCount).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "统计今日学习进度失败"})
			return
		}
		todayDay.DoneCount = int(todayCount)
		todayDay.Completed = todayDay.DoneCount >= todayDay.TargetCount
		if err := models.DB.Save(todayDay).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新今日冲刺进度失败"})
			return
		}
	}

	// Readiness score
	var totalQ int64
	if err := models.DB.Model(&models.Question{}).Count(&totalQ).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计题目总数失败"})
		return
	}
	var masteredQ int64
	if err := models.DB.Model(&models.Question{}).Where("mastery_level >= 2").Count(&masteredQ).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计掌握题目数量失败"})
		return
	}
	readiness := 0.0
	if totalQ > 0 {
		readiness = float64(masteredQ) / float64(totalQ) * 100
	}

	completedDays := 0
	for _, d := range days {
		if d.Completed {
			completedDays++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":           plan,
		"days":           days,
		"days_left":      daysLeft,
		"readiness":      math.Round(readiness*10) / 10,
		"completed_days": completedDays,
		"today":          todayDay,
	})
}

func GetSprintReport(c *gin.Context) {
	var plan models.SprintPlan
	if err := models.DB.Where("is_active = true").First(&plan).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "没有进行中的冲刺计划"})
		return
	}

	// Category mastery
	type CatMastery struct {
		CategoryName string  `json:"category_name"`
		Rate         float64 `json:"rate"`
	}
	var catMasteries []CatMastery
	if err := models.DB.Raw(`
		SELECT c.name as category_name,
			IFNULL(SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q.id) * 100, 0) as rate
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE c.id IS NOT NULL
		GROUP BY c.id, c.name
		ORDER BY rate ASC
	`).Scan(&catMasteries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计分类掌握度失败"})
		return
	}
	if catMasteries == nil {
		catMasteries = []CatMastery{}
	}

	// Overall readiness
	var totalQ int64
	if err := models.DB.Model(&models.Question{}).Count(&totalQ).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计题目总数失败"})
		return
	}
	var masteredQ int64
	if err := models.DB.Model(&models.Question{}).Where("mastery_level >= 2").Count(&masteredQ).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计掌握题目数量失败"})
		return
	}
	readiness := 0.0
	if totalQ > 0 {
		readiness = float64(masteredQ) / float64(totalQ) * 100
	}

	// Weak areas
	var weakAreas []CatMastery
	for _, cm := range catMasteries {
		if cm.Rate < 60 {
			weakAreas = append(weakAreas, cm)
		}
	}
	if weakAreas == nil {
		weakAreas = []CatMastery{}
	}

	// Pass probability estimate
	passProbability := readiness * 0.8
	if passProbability > 95 {
		passProbability = 95
	}

	var suggestion string
	switch {
	case readiness >= 80:
		suggestion = "整体掌握度良好，建议重点突破剩余薄弱分类，多做模拟面试"
	case readiness >= 60:
		suggestion = "掌握度尚可，建议加强复习薄弱分类，每天至少完成一次模拟面试"
	default:
		suggestion = fmt.Sprintf("掌握度偏低(%.0f%%)，建议集中火力攻克高频考点，优先复习待复习题目", readiness)
	}

	c.JSON(http.StatusOK, gin.H{
		"readiness":        math.Round(readiness*10) / 10,
		"pass_probability": math.Round(passProbability*10) / 10,
		"category_mastery": catMasteries,
		"weak_areas":       weakAreas,
		"suggestion":       suggestion,
		"direction":        plan.Direction,
		"exam_date":        plan.ExamDate,
	})
}

func DeleteSprint(c *gin.Context) {
	id := c.Param("id")
	err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("sprint_id = ?", id).Delete(&models.SprintDay{}).Error; err != nil {
			return err
		}
		result := tx.Delete(&models.SprintPlan{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "计划不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除冲刺计划失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}
