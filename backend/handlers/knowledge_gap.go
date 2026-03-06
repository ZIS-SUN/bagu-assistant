package handlers

import (
	"bagu-assistant/backend/models"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func GetKnowledgeGaps(c *gin.Context) {
	var gaps []models.KnowledgeGap
	query := models.DB.Preload("Question").Preload("Question.Category").Where("resolved_at IS NULL")

	if catID := c.Query("category_id"); catID != "" {
		query = query.Joins("JOIN questions ON questions.id = knowledge_gaps.question_id").
			Where("questions.category_id = ?", catID)
	}

	if err := query.Order("created_at DESC").Limit(100).Find(&gaps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取知识漏洞失败"})
		return
	}
	if gaps == nil {
		gaps = []models.KnowledgeGap{}
	}

	c.JSON(http.StatusOK, gin.H{"data": gaps})
}

func GetKnowledgeGapStats(c *gin.Context) {
	var totalGaps int64
	models.DB.Model(&models.KnowledgeGap{}).Where("resolved_at IS NULL").Count(&totalGaps)

	var resolvedThisWeek int64
	weekAgo := time.Now().AddDate(0, 0, -7)
	models.DB.Model(&models.KnowledgeGap{}).
		Where("resolved_at IS NOT NULL AND resolved_at >= ?", weekAgo).
		Count(&resolvedThisWeek)

	type CategoryGap struct {
		CategoryID   uint   `json:"category_id"`
		CategoryName string `json:"category_name"`
		Count        int64  `json:"count"`
	}
	var topCategories []CategoryGap
	models.DB.Raw(`
		SELECT c.id as category_id, c.name as category_name, COUNT(*) as count
		FROM knowledge_gaps kg
		JOIN questions q ON q.id = kg.question_id
		JOIN categories c ON c.id = q.category_id
		WHERE kg.resolved_at IS NULL
		GROUP BY c.id, c.name
		ORDER BY count DESC
		LIMIT 5
	`).Scan(&topCategories)
	if topCategories == nil {
		topCategories = []CategoryGap{}
	}

	c.JSON(http.StatusOK, gin.H{
		"total_gaps":         totalGaps,
		"resolved_this_week": resolvedThisWeek,
		"top_categories":     topCategories,
	})
}

type AddGapRequest struct {
	QuestionID uint     `json:"question_id" binding:"required"`
	GapPoints  []string `json:"gap_points" binding:"required"`
	Source     string   `json:"source"`
}

func AddKnowledgeGaps(c *gin.Context) {
	var req AddGapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	source := req.Source
	if source == "" {
		source = "ai_grade"
	}

	uniquePoints := make(map[string]struct{}, len(req.GapPoints))
	for _, point := range req.GapPoints {
		p := strings.TrimSpace(point)
		if p == "" {
			continue
		}
		uniquePoints[p] = struct{}{}
	}
	if len(uniquePoints) == 0 {
		c.JSON(http.StatusOK, gin.H{"created": 0})
		return
	}

	points := make([]string, 0, len(uniquePoints))
	for p := range uniquePoints {
		points = append(points, p)
	}

	var existingPoints []string
	if err := models.DB.Model(&models.KnowledgeGap{}).
		Where("question_id = ? AND resolved_at IS NULL AND gap_point IN ?", req.QuestionID, points).
		Pluck("gap_point", &existingPoints).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "写入知识漏洞失败"})
		return
	}

	existingSet := make(map[string]struct{}, len(existingPoints))
	for _, p := range existingPoints {
		existingSet[p] = struct{}{}
	}

	toCreate := make([]models.KnowledgeGap, 0, len(points))
	for _, p := range points {
		if _, exists := existingSet[p]; exists {
			continue
		}
		toCreate = append(toCreate, models.KnowledgeGap{
			QuestionID: req.QuestionID,
			GapPoint:   p,
			Source:     source,
		})
	}

	created := 0
	if len(toCreate) > 0 {
		if err := models.DB.CreateInBatches(&toCreate, 100).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "写入知识漏洞失败"})
			return
		}
		created = len(toCreate)
	}

	c.JSON(http.StatusOK, gin.H{"created": created})
}

func ResolveKnowledgeGap(c *gin.Context) {
	id := c.Param("id")
	now := time.Now()
	result := models.DB.Model(&models.KnowledgeGap{}).Where("id = ?", id).Update("resolved_at", &now)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记已解决失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已标记为解决"})
}
