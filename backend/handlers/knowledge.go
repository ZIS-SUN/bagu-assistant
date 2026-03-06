package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetArticles(c *gin.Context) {
	var articles []models.KnowledgeArticle
	query := models.DB.Model(&models.KnowledgeArticle{})

	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("category_id = ?", catID)
	}
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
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
	if err := query.Model(&models.KnowledgeArticle{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计文章数量失败"})
		return
	}
	if err := query.Session(&gorm.Session{}).
		Preload("Category").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Order("id DESC").
		Find(&articles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文章列表失败"})
		return
	}

	if articles == nil {
		articles = []models.KnowledgeArticle{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      articles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func GetArticle(c *gin.Context) {
	id := c.Param("id")
	var a models.KnowledgeArticle
	if err := models.DB.Preload("Category").First(&a, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": a})
}

func CreateArticle(c *gin.Context) {
	var a models.KnowledgeArticle
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&a).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文章失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": a})
}

func UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	var a models.KnowledgeArticle
	if models.DB.First(&a, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Whitelist allowed fields
	allowed := map[string]bool{
		"title": true, "content": true, "tags": true, "category_id": true,
	}
	safe := make(map[string]interface{})
	for k, v := range input {
		if allowed[k] {
			safe[k] = v
		}
	}
	if err := models.DB.Model(&a).Updates(safe).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新文章失败"})
		return
	}
	if err := models.DB.Preload("Category").First(&a, a.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取更新后的文章失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": a})
}

func DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	result := models.DB.Delete(&models.KnowledgeArticle{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

type ArticleImportPayload struct {
	Category string          `json:"category"`
	Articles []ArticleImport `json:"articles"`
}

type ArticleImport struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

func ImportArticles(c *gin.Context) {
	var payload ArticleImportPayload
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

		articles := make([]models.KnowledgeArticle, 0, len(payload.Articles))
		for _, ai := range payload.Articles {
			articles = append(articles, models.KnowledgeArticle{
				CategoryID: cat.ID,
				Title:      ai.Title,
				Content:    ai.Content,
				Tags:       strings.Join(ai.Tags, ","),
			})
		}
		if len(articles) == 0 {
			return nil
		}
		if err := tx.CreateInBatches(&articles, 200).Error; err != nil {
			return err
		}
		imported = len(articles)
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导入失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "导入成功", "imported": imported, "category": categoryName})
}
