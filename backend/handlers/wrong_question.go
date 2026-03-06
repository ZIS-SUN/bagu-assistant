package handlers

import (
	"bagu-assistant/backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetWrongQuestions(c *gin.Context) {
	var wqs []models.WrongQuestion
	query := models.DB.Model(&models.WrongQuestion{}).Where("resolved_at IS NULL")

	if catID := c.Query("category_id"); catID != "" {
		query = query.Joins("JOIN questions ON questions.id = wrong_questions.question_id").
			Where("questions.category_id = ?", catID)
	}

	// Score range filter
	if scoreRange := c.Query("score_range"); scoreRange != "" {
		switch scoreRange {
		case "0-30":
			query = query.Where("last_score >= 0 AND last_score < 30")
		case "30-60":
			query = query.Where("last_score >= 30 AND last_score < 60")
		case "60-80":
			query = query.Where("last_score >= 60 AND last_score <= 80")
		}
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	if err := query.Model(&models.WrongQuestion{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计错题数量失败"})
		return
	}

	// Sort options
	sortBy := c.DefaultQuery("sort", "added_desc")
	switch sortBy {
	case "score_asc":
		query = query.Order("last_score ASC")
	default: // "added_desc"
		query = query.Order("added_at DESC")
	}

	if err := query.Session(&gorm.Session{}).
		Preload("Question").
		Preload("Question.Category").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&wqs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取错题列表失败"})
		return
	}

	if wqs == nil {
		wqs = []models.WrongQuestion{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      wqs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func DeleteWrongQuestion(c *gin.Context) {
	id := c.Param("id")
	result := models.DB.Delete(&models.WrongQuestion{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "错题不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已移除"})
}

func RetryWrongQuestion(c *gin.Context) {
	id := c.Param("id")
	var wq models.WrongQuestion
	if err := models.DB.Preload("Question").First(&wq, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "错题不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": wq})
}

func GetWrongQuestionByQuestionID(c *gin.Context) {
	qid := c.Param("question_id")
	var wq models.WrongQuestion
	if err := models.DB.Where("question_id = ? AND resolved_at IS NULL", qid).First(&wq).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到该错题记录"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": wq})
}

func GetWrongQuestionStats(c *gin.Context) {
	// Count total unresolved wrong questions
	var total int64
	models.DB.Model(&models.WrongQuestion{}).Where("resolved_at IS NULL").Count(&total)

	// Average score
	var avgScore float64
	models.DB.Model(&models.WrongQuestion{}).Where("resolved_at IS NULL AND last_score > 0").
		Select("IFNULL(AVG(last_score), 0)").Scan(&avgScore)

	// Most problematic category (the one with most wrong questions)
	type CategoryCount struct {
		CategoryName string
		Count        int64
	}
	var topCategory CategoryCount
	models.DB.Raw(`
		SELECT c.name as category_name, COUNT(*) as count
		FROM wrong_questions wq
		JOIN questions q ON q.id = wq.question_id
		JOIN categories c ON c.id = q.category_id
		WHERE wq.resolved_at IS NULL
		GROUP BY c.id, c.name
		ORDER BY count DESC
		LIMIT 1
	`).Scan(&topCategory)

	c.JSON(http.StatusOK, gin.H{
		"total":            total,
		"avg_score":        avgScore,
		"weakest_category": topCategory.CategoryName,
		"weakest_count":    topCategory.Count,
	})
}

// GetTrainingBatch 获取错题特训列表，返回题目ID数组
func GetTrainingBatch(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	catID := c.Query("category_id")

	var questionIDs []uint
	query := models.DB.Model(&models.WrongQuestion{}).
		Select("wrong_questions.question_id").
		Where("wrong_questions.resolved_at IS NULL")

	if catID != "" {
		query = query.Joins("JOIN questions ON questions.id = wrong_questions.question_id").
			Where("questions.category_id = ?", catID)
	}

	// 优先抽取分数较低或添加时间较早的题目
	query = query.Order("wrong_questions.last_score ASC, wrong_questions.added_at ASC").Limit(limit)

	if err := query.Pluck("question_id", &questionIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取特训题目失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": questionIDs})
}
