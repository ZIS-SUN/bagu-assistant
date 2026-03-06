package handlers

import (
	"bagu-assistant/backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetLearningPath(c *gin.Context) {
	var nodes []models.LearningPathNode
	if err := models.DB.Preload("Category").Find(&nodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取学习路径节点失败"})
		return
	}

	var edges []models.LearningPathEdge
	if err := models.DB.Find(&edges).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取学习路径边失败"})
		return
	}

	// Compute mastery for each node based on linked category
	type NodeWithMastery struct {
		models.LearningPathNode
		MasteryRate float64 `json:"mastery_rate"`
		TotalQ      int     `json:"total_questions"`
		MasteredQ   int     `json:"mastered_questions"`
	}

	var enriched []NodeWithMastery
	for _, node := range nodes {
		nm := NodeWithMastery{LearningPathNode: node}
		if node.CategoryID != nil && *node.CategoryID > 0 {
			var total, mastered int64
			if err := models.DB.Model(&models.Question{}).Where("category_id = ?", node.CategoryID).Count(&total).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "统计节点题目数量失败"})
				return
			}
			if err := models.DB.Model(&models.Question{}).Where("category_id = ? AND mastery_level >= 2", node.CategoryID).Count(&mastered).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "统计节点掌握度失败"})
				return
			}
			nm.TotalQ = int(total)
			nm.MasteredQ = int(mastered)
			if total > 0 {
				nm.MasteryRate = float64(mastered) / float64(total) * 100
			}
		}
		enriched = append(enriched, nm)
	}

	if enriched == nil {
		enriched = []NodeWithMastery{}
	}
	if edges == nil {
		edges = []models.LearningPathEdge{}
	}

	// Recommended next nodes: nodes whose prerequisites are all mastered (>=60%) but self not yet mastered
	prereqMap := make(map[uint][]uint) // node -> list of prerequisite node IDs
	for _, e := range edges {
		prereqMap[e.ToID] = append(prereqMap[e.ToID], e.FromID)
	}

	masteryMap := make(map[uint]float64)
	for _, n := range enriched {
		masteryMap[n.ID] = n.MasteryRate
	}

	var recommended []uint
	for _, n := range enriched {
		if n.MasteryRate >= 60 {
			continue
		}
		prereqs := prereqMap[n.ID]
		allPrereqsMet := true
		for _, pid := range prereqs {
			if masteryMap[pid] < 60 {
				allPrereqsMet = false
				break
			}
		}
		if allPrereqsMet {
			recommended = append(recommended, n.ID)
		}
	}
	if recommended == nil {
		recommended = []uint{}
	}

	c.JSON(http.StatusOK, gin.H{
		"nodes":       enriched,
		"edges":       edges,
		"recommended": recommended,
	})
}

func CreateLearningPathNode(c *gin.Context) {
	var node models.LearningPathNode
	if err := c.ShouldBindJSON(&node); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&node).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建节点失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": node})
}

func UpdateLearningPathNode(c *gin.Context) {
	id := c.Param("id")
	var node models.LearningPathNode
	if err := models.DB.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "节点不存在"})
		return
	}
	originalID := node.ID
	if err := c.ShouldBindJSON(&node); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	node.ID = originalID
	if err := models.DB.Save(&node).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新节点失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": node})
}

func DeleteLearningPathNode(c *gin.Context) {
	id := c.Param("id")
	if err := models.DB.Where("from_id = ? OR to_id = ?", id, id).Delete(&models.LearningPathEdge{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除关联边失败"})
		return
	}
	result := models.DB.Delete(&models.LearningPathNode{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除节点失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "节点不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

func CreateLearningPathEdge(c *gin.Context) {
	var edge models.LearningPathEdge
	if err := c.ShouldBindJSON(&edge); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if edge.FromID == edge.ToID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能创建自环"})
		return
	}
	if err := models.DB.Create(&edge).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建边失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": edge})
}

func DeleteLearningPathEdge(c *gin.Context) {
	id := c.Param("id")
	result := models.DB.Delete(&models.LearningPathEdge{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除边失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "边不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

// AIGenerateLearningPath uses AI to auto-generate learning path from existing categories
func AIGenerateLearningPath(c *gin.Context) {
	var categories []models.Category
	if err := models.DB.Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类失败"})
		return
	}

	if len(categories) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有分类数据，请先创建分类"})
		return
	}

	// Auto-generate nodes from categories that don't have nodes yet
	var existingNodes []models.LearningPathNode
	if err := models.DB.Find(&existingNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取已有学习路径节点失败"})
		return
	}
	existingCatIDs := make(map[uint]bool)
	for _, n := range existingNodes {
		if n.CategoryID != nil {
			existingCatIDs[*n.CategoryID] = true
		}
	}

	created := 0
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		for i, cat := range categories {
			if existingCatIDs[cat.ID] {
				continue
			}
			node := models.LearningPathNode{
				Name:        cat.Name,
				Description: cat.Name + " 知识体系",
				CategoryID:  &cat.ID,
				PosX:        float64(i%5) * 200,
				PosY:        float64(i/5) * 150,
			}
			if err := tx.Create(&node).Error; err != nil {
				return err
			}
			created++
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成学习路径节点失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "已生成学习路径节点",
		"created": created,
	})
}
