package handlers

import (
	"bagu-assistant/backend/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type StartSessionRequest struct {
	Mode string `json:"mode" binding:"required,oneof=flashcard writing oral interview feynman"`
}

func StartLearningSession(c *gin.Context) {
	var req StartSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session := models.LearningSession{
		Mode:      req.Mode,
		StartedAt: time.Now(),
	}
	if err := models.DB.Create(&session).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建学习会话失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": session})
}

type EndSessionRequest struct {
	TotalQuestions int `json:"total_questions" binding:"min=0,max=10000"`
	CorrectCount   int `json:"correct_count" binding:"min=0,max=10000"`
	TotalExp       int `json:"total_exp" binding:"min=0,max=1000000"`
	DurationSec    int `json:"duration_sec" binding:"min=0,max=86400"`
}

func EndLearningSession(c *gin.Context) {
	id := c.Param("id")

	var session models.LearningSession
	if err := models.DB.First(&session, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
		return
	}
	if session.EndedAt != nil {
		c.JSON(http.StatusOK, gin.H{"data": session})
		return
	}

	var req EndSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var aggregate struct {
		TotalQuestions int64
		CorrectCount   int64
		TotalExp       int64
		DurationSec    int64
	}
	if err := models.DB.Model(&models.SessionItem{}).
		Where("session_id = ?", session.ID).
		Select(`
			COUNT(*) AS total_questions,
			COALESCE(SUM(CASE WHEN mastery_level >= 2 THEN 1 ELSE 0 END), 0) AS correct_count,
			COALESCE(SUM(exp_gained), 0) AS total_exp,
			COALESCE(SUM(time_sec), 0) AS duration_sec
		`).
		Scan(&aggregate).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "聚合会话数据失败"})
		return
	}

	now := time.Now()
	session.EndedAt = &now
	if aggregate.TotalQuestions > 0 {
		session.TotalQuestions = int(aggregate.TotalQuestions)
		session.CorrectCount = int(aggregate.CorrectCount)
		session.TotalExp = int(aggregate.TotalExp)
		session.DurationSec = int(aggregate.DurationSec)
	} else {
		// Backward compatibility: old clients may only submit totals without session_items.
		session.TotalQuestions = req.TotalQuestions
		session.CorrectCount = req.CorrectCount
		session.TotalExp = req.TotalExp
		session.DurationSec = req.DurationSec
	}

	if err := models.DB.Save(&session).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新会话失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": session})
}

type AddSessionItemRequest struct {
	QuestionID   uint   `json:"question_id" binding:"required"`
	UserAnswer   string `json:"user_answer"`
	AIScore      int    `json:"ai_score" binding:"min=0,max=100"`
	MasteryLevel int    `json:"mastery_level" binding:"min=0,max=3"`
	TimeSec      int    `json:"time_sec" binding:"min=0,max=7200"`
	ExpGained    int    `json:"exp_gained" binding:"min=0,max=10000"`
}

func AddSessionItem(c *gin.Context) {
	sessionID := c.Param("id")

	var session models.LearningSession
	if err := models.DB.First(&session, sessionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
		return
	}
	if session.EndedAt != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话已结束，不能继续追加答题记录"})
		return
	}

	var req AddSessionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var question models.Question
	if err := models.DB.Select("id").First(&question, req.QuestionID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "题目不存在"})
		return
	}

	item := models.SessionItem{
		SessionID:    session.ID,
		QuestionID:   req.QuestionID,
		UserAnswer:   req.UserAnswer,
		AIScore:      req.AIScore,
		MasteryLevel: req.MasteryLevel,
		TimeSec:      req.TimeSec,
		ExpGained:    req.ExpGained,
		AnsweredAt:   time.Now(),
	}

	if err := models.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存答题记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": item})
}

func GetSessionTimeline(c *gin.Context) {
	sessionID := c.Param("id")

	var items []models.SessionItem
	if err := models.DB.Preload("Question").
		Where("session_id = ?", sessionID).
		Order("answered_at ASC").
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取答题记录失败"})
		return
	}
	if items == nil {
		items = []models.SessionItem{}
	}

	// Find best and worst
	var bestIdx, worstIdx int
	bestScore, worstScore := -1, 101
	for i, item := range items {
		if item.AIScore > bestScore {
			bestScore = item.AIScore
			bestIdx = i
		}
		if item.AIScore > 0 && item.AIScore < worstScore {
			worstScore = item.AIScore
			worstIdx = i
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"best_idx":  bestIdx,
		"worst_idx": worstIdx,
	})
}

func GetRecentSessions(c *gin.Context) {
	var sessions []models.LearningSession
	if err := models.DB.Where("ended_at IS NOT NULL").
		Order("started_at DESC").Limit(20).
		Find(&sessions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取学习历史失败"})
		return
	}
	if sessions == nil {
		sessions = []models.LearningSession{}
	}
	c.JSON(http.StatusOK, gin.H{"data": sessions})
}
