package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetQuestions(c *gin.Context) {
	var questions []models.Question
	query := models.DB.Model(&models.Question{})

	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("category_id = ?", catID)
	}
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("title LIKE ? OR answer LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if difficulty := c.Query("difficulty"); difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}
	if mastery := c.Query("mastery_level"); mastery != "" {
		query = query.Where("mastery_level = ?", mastery)
	}
	if tag := c.Query("tag"); tag != "" {
		query = query.Where("tags LIKE ?", "%"+tag+"%")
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
	if err := query.Model(&models.Question{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计题目数量失败"})
		return
	}
	if err := query.Session(&gorm.Session{}).
		Preload("Category").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Order("id DESC").
		Find(&questions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取题目列表失败"})
		return
	}

	if questions == nil {
		questions = []models.Question{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      questions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func GetQuestion(c *gin.Context) {
	id := c.Param("id")
	var q models.Question
	if err := models.DB.Preload("Category").First(&q, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": q})
}

func CreateQuestion(c *gin.Context) {
	var q models.Question
	if err := c.ShouldBindJSON(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&q).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建题目失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": q})
}

func UpdateQuestion(c *gin.Context) {
	id := c.Param("id")
	var q models.Question
	if models.DB.First(&q, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Whitelist allowed fields
	allowed := map[string]bool{
		"title": true, "answer": true, "difficulty": true,
		"tags": true, "source": true, "category_id": true,
	}
	safe := make(map[string]interface{})
	for k, v := range input {
		if allowed[k] {
			safe[k] = v
		}
	}
	if err := models.DB.Model(&q).Updates(safe).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新题目失败"})
		return
	}
	if err := models.DB.Preload("Category").First(&q, q.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取更新后的题目失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": q})
}

func DeleteQuestion(c *gin.Context) {
	id := c.Param("id")
	err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("question_id = ?", id).Delete(&models.LearningRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("question_id = ?", id).Delete(&models.WrongQuestion{}).Error; err != nil {
			return err
		}
		result := tx.Delete(&models.Question{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

type ImportPayload struct {
	Category  string           `json:"category"`
	Questions []ImportQuestion `json:"questions"`
}

type ImportQuestion struct {
	Title      string   `json:"title"`
	Answer     string   `json:"answer"`
	Difficulty int      `json:"difficulty"`
	Tags       []string `json:"tags"`
}

func ImportQuestions(c *gin.Context) {
	var payload ImportPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON格式错误: " + err.Error()})
		return
	}

	imported := 0
	var categoryName string

	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		var cat models.Category
		result := tx.Where("name = ?", payload.Category).First(&cat)
		if result.Error != nil {
			if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return result.Error
			}
			cat = models.Category{Name: payload.Category}
			if err := tx.Create(&cat).Error; err != nil {
				return err
			}
		}
		categoryName = cat.Name

		questions := make([]models.Question, 0, len(payload.Questions))
		for _, iq := range payload.Questions {
			diff := iq.Difficulty
			if diff < 1 {
				diff = 1
			}
			if diff > 5 {
				diff = 5
			}

			questions = append(questions, models.Question{
				CategoryID: cat.ID,
				Title:      iq.Title,
				Answer:     iq.Answer,
				Difficulty: diff,
				Tags:       strings.Join(iq.Tags, ","),
			})
		}
		if len(questions) == 0 {
			return nil
		}
		if err := tx.CreateInBatches(&questions, 200).Error; err != nil {
			return err
		}
		imported = len(questions)
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导入失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "导入成功",
		"imported": imported,
		"category": categoryName,
	})
}

func GetReviewQuestions(c *gin.Context) {
	now := time.Now()
	var questions []models.Question
	if err := models.DB.Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
		Preload("Category").
		Order("next_review_at ASC").
		Limit(50).
		Find(&questions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取待复习题目失败"})
		return
	}

	if questions == nil {
		questions = []models.Question{}
	}
	c.JSON(http.StatusOK, gin.H{"data": questions})
}

// GetSmartOrderQuestions returns questions in an intelligently mixed order:
// 1. Overdue reviews (by urgency)
// 2. Interleaved with new questions (by ascending difficulty)
// 3. Within each group, alternates to prevent monotony
func GetSmartOrderQuestions(c *gin.Context) {
	categoryID := c.Query("category_id")
	now := time.Now()

	// Phase 1: Due for review, ordered by how overdue they are
	var dueQuestions []models.Question
	dueQuery := models.DB.Preload("Category").
		Where("next_review_at IS NOT NULL AND next_review_at <= ?", now)
	if categoryID != "" {
		dueQuery = dueQuery.Where("category_id = ?", categoryID)
	}
	if err := dueQuery.Order("next_review_at ASC").Limit(20).Find(&dueQuestions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取待复习题目失败"})
		return
	}

	// Phase 2: Low mastery questions (not yet due, but struggling), by difficulty ASC
	var weakQuestions []models.Question
	weakQuery := models.DB.Preload("Category").
		Where("mastery_level < 2 AND mastery_level > 0 AND (next_review_at IS NULL OR next_review_at > ?)", now)
	if categoryID != "" {
		weakQuery = weakQuery.Where("category_id = ?", categoryID)
	}
	if err := weakQuery.Order("ease_factor ASC, difficulty ASC").Limit(10).Find(&weakQuestions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取薄弱题目失败"})
		return
	}

	// Phase 3: New questions (never studied), easiest first
	var newQuestions []models.Question
	newQuery := models.DB.Preload("Category").
		Where("mastery_level = 0 AND review_count = 0")
	if categoryID != "" {
		newQuery = newQuery.Where("category_id = ?", categoryID)
	}
	if err := newQuery.Order("difficulty ASC").Limit(20).Find(&newQuestions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取新题失败"})
		return
	}

	// Interleave: 2 due -> 1 weak -> 1 new -> repeat
	var result []models.Question
	seen := make(map[uint]bool)
	di, wi, ni := 0, 0, 0

	addIfNew := func(q models.Question) {
		if !seen[q.ID] {
			seen[q.ID] = true
			result = append(result, q)
		}
	}

	for di < len(dueQuestions) || wi < len(weakQuestions) || ni < len(newQuestions) {
		for count := 0; count < 2 && di < len(dueQuestions); count++ {
			addIfNew(dueQuestions[di])
			di++
		}
		if wi < len(weakQuestions) {
			addIfNew(weakQuestions[wi])
			wi++
		}
		if ni < len(newQuestions) {
			addIfNew(newQuestions[ni])
			ni++
		}
	}

	if result == nil {
		result = []models.Question{}
	}
	c.JSON(http.StatusOK, gin.H{"data": result, "total": len(result)})
}
