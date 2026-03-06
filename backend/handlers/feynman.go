package handlers

import (
	"bagu-assistant/backend/models"
	llm "bagu-assistant/backend/services/llm"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

const feynmanTeachPrompt = `你是一个完全不懂计算机的小白学生。用户正在尝试向你讲解一个技术概念。

你的任务是：
1. 对用户的解释提出真诚的疑问（不要假装听懂了）
2. 如果用户用了专业术语，要求用更简单的话解释（比如"你说的'哈希'是什么意思？能用生活中的例子说明吗？"）
3. 如果用户的解释有错误或矛盾，礼貌地指出（比如"等等，你前面说A，现在又说B，这不矛盾吗？"）
4. 经常要求举例说明（"能给我举个实际的例子吗？"）
5. 绝对不要主动给出正确答案或补充知识
6. 保持好奇和求知的态度，像一个真正想学习的学生
7. 每次只提一个问题或疑问，不要一次问太多`

const feynmanDiagnosePrompt = `你是一个专业的学习评估专家。请分析用户对某个技术概念的讲解质量。

题目：%s
标准答案（参考）：%s

以下是用户向"小白学生"的讲解对话记录：
%s

请严格按以下JSON格式返回（不要包含其他内容）：
{
  "feynman_score": 0-100的分数,
  "understood_points": ["用户正确理解并成功讲解的知识点"],
  "gaps": ["用户遗漏或讲错的知识点"],
  "simplicity_score": 0-100的通俗易懂程度评分,
  "depth_score": 0-100的深度评分,
  "suggestion": "具体的改进建议，指出应该重点补充哪些知识"
}`

type FeynmanTeachRequest struct {
	SessionID  uint   `json:"session_id"`
	QuestionID uint   `json:"question_id" binding:"required"`
	Message    string `json:"message" binding:"required"`
}

type FeynmanDiagnoseRequest struct {
	SessionID  uint `json:"session_id" binding:"required"`
	QuestionID uint `json:"question_id" binding:"required"`
}

func FeynmanTeach(c *gin.Context) {
	var req FeynmanTeachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("feynman")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var q models.Question
	if models.DB.First(&q, req.QuestionID).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}

	var session models.ChatSession
	if req.SessionID > 0 {
		if err := models.DB.First(&session, req.SessionID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
			return
		}
		if session.QuestionID != req.QuestionID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "会话与题目不匹配"})
			return
		}
	} else {
		session = models.ChatSession{
			Title:      "费曼学习: " + truncate(q.Title, 20),
			QuestionID: req.QuestionID,
		}
		if err := models.DB.Create(&session).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建会话失败"})
			return
		}
	}

	if err := models.DB.Create(&models.ChatMessage{
		SessionID: session.ID,
		Role:      "user",
		Content:   req.Message,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存消息失败"})
		return
	}

	var history []models.ChatMessage
	if err := models.DB.Where("session_id = ?", session.ID).Order("created_at ASC").Find(&history).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取会话历史失败"})
		return
	}

	systemMsg := feynmanTeachPrompt + fmt.Sprintf("\n\n用户正在讲解的题目是：%s", q.Title)

	messages := []llm.Message{
		{Role: "system", Content: systemMsg},
	}
	for _, msg := range history {
		if msg.Role == "user" || msg.Role == "assistant" {
			messages = append(messages, llm.Message{
				Role:    msg.Role,
				Content: msg.Content,
			})
		}
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI调用失败: " + err.Error()})
		return
	}

	if err := models.DB.Create(&models.ChatMessage{
		SessionID: session.ID,
		Role:      "assistant",
		Content:   reply,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存AI回复失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reply":      reply,
		"session_id": session.ID,
	})
}

func FeynmanDiagnose(c *gin.Context) {
	var req FeynmanDiagnoseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("feynman")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var q models.Question
	if models.DB.First(&q, req.QuestionID).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}

	var session models.ChatSession
	if err := models.DB.First(&session, req.SessionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
		return
	}
	if session.QuestionID != req.QuestionID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "会话与题目不匹配"})
		return
	}

	var history []models.ChatMessage
	if err := models.DB.Where("session_id = ?", req.SessionID).Order("created_at ASC").Find(&history).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取会话历史失败"})
		return
	}

	if len(history) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该会话没有对话记录，无法诊断"})
		return
	}

	dialogue := ""
	for _, msg := range history {
		role := "学生(AI)"
		if msg.Role == "user" {
			role = "讲解者(用户)"
		}
		dialogue += fmt.Sprintf("%s: %s\n\n", role, msg.Content)
	}

	prompt := fmt.Sprintf(feynmanDiagnosePrompt, q.Title, q.Answer, dialogue)

	messages := []llm.Message{
		{Role: "system", Content: "你是一个专业的学习评估专家，擅长评估费曼学习法的教学质量。"},
		{Role: "user", Content: prompt},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI调用失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"diagnosis":       reply,
		"question_title":  q.Title,
		"standard_answer": q.Answer,
	})
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "..."
}
