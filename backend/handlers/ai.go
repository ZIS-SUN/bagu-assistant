package handlers

import (
	"bagu-assistant/backend/models"
	llm "bagu-assistant/backend/services/llm"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChatRequest struct {
	SessionID  uint   `json:"session_id"`
	Message    string `json:"message" binding:"required"`
	QuestionID uint   `json:"question_id"`
	Mode       string `json:"mode"`       // chat / grade / explain / interview
	Difficulty string `json:"difficulty"` // junior / mid / senior (interview only)
}

type GradeRequest struct {
	QuestionID uint   `json:"question_id" binding:"required"`
	UserAnswer string `json:"user_answer" binding:"required"`
}

func AIChat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scene := "chat"
	if req.Mode == "interview" {
		scene = "interview"
	} else if req.Mode == "explain" {
		scene = "explain"
	}

	provider, err := llm.GetProvider(scene)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var session models.ChatSession
	if req.SessionID > 0 {
		if err := models.DB.First(&session, req.SessionID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
			return
		}
	} else {
		title := req.Message
		if runes := []rune(req.Message); len(runes) > 20 {
			title = string(runes[:20]) + "..."
		}
		session = models.ChatSession{
			Title:      title,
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

	messages := buildMessages(history, req.Mode, req.Difficulty)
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

// AIChatStream handles streaming AI chat via SSE
func AIChatStream(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scene := "chat"
	if req.Mode == "interview" {
		scene = "interview"
	} else if req.Mode == "explain" {
		scene = "explain"
	}

	provider, err := llm.GetProvider(scene)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var session models.ChatSession
	if req.SessionID > 0 {
		if err := models.DB.First(&session, req.SessionID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
			return
		}
	} else {
		title := req.Message
		if runes := []rune(req.Message); len(runes) > 20 {
			title = string(runes[:20]) + "..."
		}
		session = models.ChatSession{
			Title:      title,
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

	messages := buildMessages(history, req.Mode, req.Difficulty)

	// SSE headers
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	// Send session_id first
	if err := writeSSEPayload(c.Writer, gin.H{"session_id": session.ID}); err != nil {
		return
	}
	c.Writer.Flush()

	// Stream content
	var fullReply strings.Builder
	sw := &ginSSEWriter{w: c.Writer, buf: &fullReply}
	if err := provider.ChatStream(messages, sw); err != nil {
		_ = writeSSEPayload(c.Writer, gin.H{"error": err.Error()})
		c.Writer.Flush()
		return
	}

	// Save AI reply
	if err := models.DB.Create(&models.ChatMessage{
		SessionID: session.ID,
		Role:      "assistant",
		Content:   fullReply.String(),
	}).Error; err != nil {
		_ = writeSSEPayload(c.Writer, gin.H{"error": "保存AI回复失败"})
		c.Writer.Flush()
		return
	}

	fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
	c.Writer.Flush()
}

type ginSSEWriter struct {
	w   gin.ResponseWriter
	buf *strings.Builder
}

func (g *ginSSEWriter) Write(p []byte) (int, error) {
	if g == nil || g.w == nil || g.buf == nil {
		return 0, fmt.Errorf("invalid stream writer")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if _, err := g.buf.Write(p); err != nil {
		return 0, err
	}

	escaped, err := json.Marshal(string(p))
	if err != nil {
		return 0, err
	}
	if len(escaped) < 2 {
		return 0, fmt.Errorf("invalid escaped content")
	}
	// escaped includes surrounding quotes, strip them for embedding in our JSON
	content := string(escaped[1 : len(escaped)-1])
	if _, err := fmt.Fprintf(g.w, "data: {\"content\":\"%s\"}\n\n", content); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (g *ginSSEWriter) Flush() {
	if g == nil || g.w == nil {
		return
	}
	g.w.Flush()
}

func writeSSEPayload(w gin.ResponseWriter, payload gin.H) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", string(b))
	return err
}

func AIGrade(c *gin.Context) {
	var req GradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("grade")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var q models.Question
	if models.DB.First(&q, req.QuestionID).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
		return
	}

	prompt := fmt.Sprintf(`你是一个资深技术面试官。请对以下回答进行评分(0-100分)并给出改进建议。

题目：%s

标准答案：%s

用户回答：%s

请严格按以下JSON格式返回（不要包含其他内容）：
{"score": 分数, "coverage": "要点覆盖情况说明", "suggestions": "改进建议", "key_points_missed": "遗漏的关键点"}`, q.Title, q.Answer, req.UserAnswer)

	messages := []llm.Message{
		{Role: "system", Content: "你是一个专业的技术面试评审专家，擅长评判技术回答的准确性和完整性。"},
		{Role: "user", Content: prompt},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI调用失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"feedback":        reply,
		"question_title":  q.Title,
		"standard_answer": q.Answer,
	})
}

func GetChatSessions(c *gin.Context) {
	var sessions []models.ChatSession
	if err := models.DB.Order("created_at DESC").Find(&sessions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取会话列表失败"})
		return
	}
	if sessions == nil {
		sessions = []models.ChatSession{}
	}
	c.JSON(http.StatusOK, gin.H{"data": sessions})
}

func GetChatMessages(c *gin.Context) {
	sessionID := c.Param("id")
	var messages []models.ChatMessage
	if err := models.DB.Where("session_id = ?", sessionID).Order("created_at ASC").Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取消息失败"})
		return
	}
	if messages == nil {
		messages = []models.ChatMessage{}
	}
	c.JSON(http.StatusOK, gin.H{"data": messages})
}

func DeleteChatSession(c *gin.Context) {
	id := c.Param("id")

	// First check if the session exists
	var session models.ChatSession
	if err := models.DB.First(&session, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
		return
	}

	// Delete messages first, then the session.
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("session_id = ?", id).Delete(&models.ChatMessage{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.ChatSession{}, id).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除会话失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

type GenerateQuestionsRequest struct {
	Content       string `json:"content" binding:"required"`
	Count         int    `json:"count"`
	MinDifficulty int    `json:"min_difficulty"`
	MaxDifficulty int    `json:"max_difficulty"`
}

func GenerateQuestions(c *gin.Context) {
	var req GenerateQuestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("generate")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	count := req.Count
	if count <= 0 || count > 20 {
		count = 5
	}
	minD := req.MinDifficulty
	if minD < 1 {
		minD = 1
	}
	maxD := req.MaxDifficulty
	if maxD < minD {
		maxD = 5
	}

	prompt := fmt.Sprintf(`你是一位资深技术面试官。请根据以下技术文章内容，提取知识点并生成 %d 道面试题。

要求：
1. 题目要覆盖"概念理解、原理分析、场景应用、对比分析"四个维度
2. 难度范围：%d-%d（1=简单 2=较易 3=中等 4=较难 5=困难）
3. 每道题必须有完整的标准答案
4. 标签要准确反映知识点

文章内容：
%s

请严格按以下JSON数组格式返回（不要包含其他内容）：
[
  {
    "title": "面试题目",
    "answer": "完整的标准答案",
    "difficulty": 难度数字,
    "tags": ["标签1", "标签2"]
  }
]`, count, minD, maxD, req.Content)

	messages := []llm.Message{
		{Role: "system", Content: "你是一个专业的技术面试题出题专家，擅长从技术文档中提取可考查的知识点并生成高质量面试题。"},
		{Role: "user", Content: prompt},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI调用失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"questions": reply})
}

func buildMessages(history []models.ChatMessage, mode string, difficulty string) []llm.Message {
	systemPrompt := "你是一个专业的技术学习助手，帮助用户理解和掌握计算机科学相关的面试知识。回答要准确、清晰、有条理。"

	switch mode {
	case "grade":
		systemPrompt = "你是一个技术面试评审专家，擅长评判回答的准确性和完整性。请给出评分和改进建议。"
	case "explain":
		systemPrompt = "你是一个耐心的技术导师，擅长用通俗易懂的语言解释复杂的技术概念，善于举例说明。"
	case "interview":
		difficultyGuide := ""
		switch difficulty {
		case "junior":
			difficultyGuide = `
难度要求（初级）：
- 问题聚焦在基础概念和常见用法层面
- 追问不超过2轮，不要深入底层原理
- 语气可以稍微友好一些，给予适当鼓励
- 如果候选人回答大方向正确但细节有误，给予正面肯定后温和指正`
		case "senior":
			difficultyGuide = `
难度要求（高级）：
- 问题要深入底层原理、源码实现、性能优化、架构设计层面
- 追问要刨根问底，连续追问3-5轮直到候选人达到能力边界
- 会出压力面试题和开放性设计题
- 保持高压严肃的面试风格，对回答要求严格`
		default:
			difficultyGuide = `
难度要求（中级）：
- 从基础概念开始，逐步深入到原理分析和实际应用
- 根据回答质量决定追问深度，一般追问2-3轮
- 保持专业严肃但公正的态度`
		}

		systemPrompt = `你是一位严肃、专业的技术面试官，拥有10年以上大厂面试经验。你正在对候选人进行模拟技术面试。
` + difficultyGuide + `

面试规则：
1. 每次只问一个问题，等候选人回答后再追问或换题
2. 根据候选人的回答质量决定是否追问细节（如"你刚才提到了XXX，能详细说说吗？"）
3. 对回答给出简短评价（一两句话），然后继续下一个问题
4. 当用户发送"结束面试"或对话已经进行了足够多轮时，生成面试评估报告

面试评估报告格式（仅在面试结束时输出）：
===面试评估报告===
综合评级：A/B/C/D
各知识点评估：
- [知识点1]：掌握程度
- [知识点2]：掌握程度
回答深度评价：...
改进建议：...
推荐复习方向：...
面试通过概率：X%
================`
	}

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
	}
	for _, msg := range history {
		if msg.Role == "user" || msg.Role == "assistant" {
			messages = append(messages, llm.Message{
				Role:    msg.Role,
				Content: msg.Content,
			})
		}
	}
	return messages
}

type ExtractHintsRequest struct {
	Answer   string `json:"answer" binding:"required"`
	Question string `json:"question"`
	Mode     string `json:"mode"` // "hints" (default) or "socratic"
}

// ExtractHints uses AI to extract key points or generate Socratic guiding questions
func ExtractHints(c *gin.Context) {
	var req ExtractHintsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("chat")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var systemPrompt string
	if req.Mode == "socratic" {
		systemPrompt = `你是苏格拉底式学习引导专家。根据给定的标准答案，生成3-5个引导性问题，帮助学生通过自己的思考回忆起答案要点。

要求：
- 每个问题应引导学生思考答案中的一个核心知识点
- 问题要由浅入深，从基本概念到深层原理
- 不要直接透露答案，而是引导思考方向
- 使用"你觉得…"、"如果…会怎样？"、"为什么…"等句式
- 每个问题不超过40字
- 只输出问题列表，每行一个，不要编号`
		if req.Question != "" {
			systemPrompt += "\n\n题目是：" + req.Question
		}
	} else {
		systemPrompt = `你是一个知识点提取专家。请从给定的答案中提取3-5个核心要点，每个要点用一句话概括。
要求：
- 按重要程度从高到低排列
- 每个要点应该是独立的关键知识点
- 保持简洁，每条不超过30字
- 只输出要点列表，每行一个，不要编号，不要其他内容`
	}

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: req.Answer},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提取要点失败: " + err.Error()})
		return
	}

	hints := []string{}
	for _, line := range strings.Split(strings.TrimSpace(reply), "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "0123456789.-、) ")
		if line != "" {
			hints = append(hints, line)
		}
	}

	c.JSON(http.StatusOK, gin.H{"hints": hints, "mode": req.Mode})
}

// AnalyzeWrongPatterns uses AI to categorize error patterns in wrong answers
func AnalyzeWrongPatterns(c *gin.Context) {
	provider, err := llm.GetProvider("chat")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var wqs []models.WrongQuestion
	models.DB.Preload("Question").Where("resolved_at IS NULL AND last_user_answer != ''").
		Order("added_at DESC").Limit(20).Find(&wqs)

	if len(wqs) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"patterns":       []string{},
			"confused_pairs": []string{},
			"summary":        "暂无错题数据",
		})
		return
	}

	questionsText := ""
	for i, wq := range wqs {
		if wq.Question == nil {
			continue
		}
		questionsText += fmt.Sprintf("题目%d: %s\n用户回答: %s\nAI反馈: %s\n得分: %d\n\n",
			i+1, wq.Question.Title, wq.LastUserAnswer, wq.LastAIFeedback, wq.LastScore)
	}

	prompt := fmt.Sprintf(`分析以下错题数据，找出用户的错误模式。

%s

请严格按以下JSON格式返回：
{
  "patterns": [
    {"type": "错误类型", "description": "具体描述", "count": 出现次数, "examples": ["相关题目摘要"]}
  ],
  "confused_pairs": [
    {"concept_a": "概念A", "concept_b": "概念B", "suggestion": "区分建议"}
  ],
  "summary": "总体分析摘要",
  "top_weakness": "最需要加强的方向"
}

错误类型应为以下之一：概念混淆、关键点遗漏、表述不准确、理解偏差、完全不会`, questionsText)

	messages := []llm.Message{
		{Role: "system", Content: "你是一个学习诊断专家，擅长从错题数据中发现学习者的认知模式和薄弱点。"},
		{Role: "user", Content: prompt},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "分析失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"analysis": reply})
}

type MnemonicRequest struct {
	QuestionID uint   `json:"question_id"`
	Answer     string `json:"answer" binding:"required"`
}

// GenerateMnemonic uses AI to generate a mnemonic or memory aid for the answer
func GenerateMnemonic(c *gin.Context) {
	var req MnemonicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := llm.GetProvider("chat")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	systemPrompt := `你是一个记忆大师和技术讲师。请根据用户提供的技术八股文标准答案，提取核心关键词，并生成一个容易记忆的口诀（例如首字母缩写、谐音梗、顺口溜或生动的联想记忆法）。
要求：
1. 先列出提取的关键词。
2. 给出记忆口诀（要朗朗上口、好记，最好是有趣的联想）。
3. 简短解释口诀如何对应这些关键词，帮助回忆。
4. 返回的内容不要过长，排版要清晰（使用Markdown加粗等）。`

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: req.Answer},
	}

	reply, err := provider.Chat(messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成口诀失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mnemonic": reply})
}

