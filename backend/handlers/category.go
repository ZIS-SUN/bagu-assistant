package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetCategories(c *gin.Context) {
	var cats []models.Category
	if err := models.DB.Order("sort_order ASC, id ASC").Find(&cats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cats})
}

func CreateCategory(c *gin.Context) {
	var cat models.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cat.Name = strings.TrimSpace(cat.Name)
	if cat.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称不能为空"})
		return
	}

	result := models.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "parent_id"},
			{Name: "name"},
		},
		DoNothing: true,
	}).Create(&cat)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建分类失败"})
		return
	}

	// Conflict-safe under concurrent writes: return existing row when insert is skipped.
	if result.RowsAffected == 0 {
		var existing models.Category
		if err := models.DB.Where("name = ? AND parent_id = ?", cat.Name, cat.ParentID).First(&existing).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建分类失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": existing})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": cat})
}

func UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var cat models.Category
	if models.DB.First(&cat, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "分类不存在"})
		return
	}
	var input models.Category
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称不能为空"})
		return
	}
	input.Name = strings.TrimSpace(input.Name)

	// Prevent self-parenting.
	if input.ParentID == cat.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类不能设置为自己的子分类"})
		return
	}

	// Avoid duplicate categories under the same parent.
	var dup models.Category
	err := models.DB.Where("name = ? AND parent_id = ? AND id <> ?", input.Name, input.ParentID, cat.ID).First(&dup).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "同级已存在同名分类"})
		return
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新分类失败"})
		return
	}

	cat.Name = input.Name
	cat.ParentID = input.ParentID
	cat.Icon = input.Icon
	cat.SortOrder = input.SortOrder
	if err := models.DB.Save(&cat).Error; err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "同级已存在同名分类"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新分类失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cat})
}

func DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	var childCount int64
	if err := models.DB.Model(&models.Category{}).Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类子节点失败"})
		return
	}
	if childCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该分类下存在子分类，请先删除或迁移"})
		return
	}

	var questionCount int64
	if err := models.DB.Model(&models.Question{}).Where("category_id = ?", id).Count(&questionCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类题目失败"})
		return
	}
	if questionCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该分类下存在题目，请先迁移或删除题目"})
		return
	}

	var articleCount int64
	if err := models.DB.Model(&models.KnowledgeArticle{}).Where("category_id = ?", id).Count(&articleCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类文章失败"})
		return
	}
	if articleCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该分类下存在知识文章，请先迁移或删除文章"})
		return
	}

	result := models.DB.Delete(&models.Category{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "分类不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetCategoryTree(c *gin.Context) {
	var cats []models.Category
	if err := models.DB.Order("sort_order ASC, id ASC").Find(&cats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类失败"})
		return
	}

	type TreeNode struct {
		models.Category
		Children      []TreeNode `json:"children"`
		QuestionCount int64      `json:"question_count"`
	}

	// Single query to get all category question counts
	type CatCount struct {
		CategoryID uint
		Count      int64
	}
	var counts []CatCount
	if err := models.DB.Model(&models.Question{}).
		Select("category_id, COUNT(*) as count").
		Group("category_id").
		Find(&counts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计分类题目数量失败"})
		return
	}
	countMap := make(map[uint]int64)
	for _, cc := range counts {
		countMap[cc.CategoryID] = cc.Count
	}

	idSet := make(map[uint]struct{}, len(cats))
	for _, cat := range cats {
		idSet[cat.ID] = struct{}{}
	}

	childrenByParent := make(map[uint][]models.Category)
	var rootsRaw []models.Category
	for _, cat := range cats {
		if cat.ParentID == 0 {
			rootsRaw = append(rootsRaw, cat)
			continue
		}
		if _, ok := idSet[cat.ParentID]; !ok {
			// Orphan nodes are treated as roots.
			rootsRaw = append(rootsRaw, cat)
			continue
		}
		childrenByParent[cat.ParentID] = append(childrenByParent[cat.ParentID], cat)
	}

	var buildTree func(cat models.Category, path map[uint]bool) TreeNode
	buildTree = func(cat models.Category, path map[uint]bool) TreeNode {
		node := TreeNode{
			Category:      cat,
			Children:      []TreeNode{},
			QuestionCount: countMap[cat.ID],
		}

		// Guard against accidental cyclic parent references.
		if path[cat.ID] {
			return node
		}

		nextPath := make(map[uint]bool, len(path)+1)
		for k, v := range path {
			nextPath[k] = v
		}
		nextPath[cat.ID] = true

		for _, child := range childrenByParent[cat.ID] {
			node.Children = append(node.Children, buildTree(child, nextPath))
		}
		return node
	}

	roots := make([]TreeNode, 0, len(rootsRaw))
	for _, root := range rootsRaw {
		roots = append(roots, buildTree(root, map[uint]bool{}))
	}

	if roots == nil {
		roots = []TreeNode{}
	}
	c.JSON(http.StatusOK, gin.H{"data": roots})
}
