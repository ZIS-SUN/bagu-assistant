package routes

import (
	"bagu-assistant/backend/handlers"
	"bagu-assistant/backend/middleware"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorRecovery())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestValidator())

	api := r.Group("/api")
	api.Use(middleware.APIKeyAuth())
	{
		cat := api.Group("/categories")
		{
			cat.GET("", handlers.GetCategories)
			cat.GET("/tree", handlers.GetCategoryTree)
			cat.POST("", handlers.CreateCategory)
			cat.PUT("/:id", handlers.UpdateCategory)
			cat.DELETE("/:id", handlers.DeleteCategory)
		}

		q := api.Group("/questions")
		{
			q.GET("", handlers.GetQuestions)
			q.GET("/:id", handlers.GetQuestion)
			q.POST("", handlers.CreateQuestion)
			q.PUT("/:id", handlers.UpdateQuestion)
			q.DELETE("/:id", handlers.DeleteQuestion)
			q.POST("/import", handlers.ImportQuestions)
			q.GET("/review", handlers.GetReviewQuestions)
			q.GET("/smart-order", handlers.GetSmartOrderQuestions)
		}

		learn := api.Group("/learning")
		{
			learn.POST("/record", handlers.CreateLearningRecord)
			learn.GET("/records", handlers.GetLearningRecords)
			learn.GET("/stats", handlers.GetStats)
			learn.GET("/report/weekly", handlers.GetWeeklyReport)
			learn.GET("/report/monthly", handlers.GetMonthlyReport)
		}

		knowledge := api.Group("/knowledge")
		{
			knowledge.GET("", handlers.GetArticles)
			knowledge.GET("/:id", handlers.GetArticle)
			knowledge.POST("", handlers.CreateArticle)
			knowledge.PUT("/:id", handlers.UpdateArticle)
			knowledge.DELETE("/:id", handlers.DeleteArticle)
			knowledge.POST("/import", handlers.ImportArticles)
		}

		ai := api.Group("/ai")
		{
			ai.POST("/chat", handlers.AIChat)
			ai.POST("/chat/stream", handlers.AIChatStream)
			ai.POST("/grade", handlers.AIGrade)
			ai.POST("/generate-questions", handlers.GenerateQuestions)
			ai.POST("/extract-hints", handlers.ExtractHints)
			ai.POST("/feynman/teach", handlers.FeynmanTeach)
			ai.POST("/feynman/diagnose", handlers.FeynmanDiagnose)
			ai.POST("/mnemonic", handlers.GenerateMnemonic)
			ai.GET("/sessions", handlers.GetChatSessions)
			ai.GET("/sessions/:id/messages", handlers.GetChatMessages)
			ai.DELETE("/sessions/:id", handlers.DeleteChatSession)
		}

		voice := api.Group("/voice")
		{
			voice.POST("/tts", handlers.VoiceTTS)
			voice.POST("/stt", handlers.VoiceSTT)
		}

		wrong := api.Group("/wrong-questions")
		{
			wrong.GET("", handlers.GetWrongQuestions)
			wrong.GET("/stats", handlers.GetWrongQuestionStats)
			wrong.GET("/training-batch", handlers.GetTrainingBatch)
			wrong.GET("/by-question/:question_id", handlers.GetWrongQuestionByQuestionID)
			wrong.DELETE("/:id", handlers.DeleteWrongQuestion)
			wrong.POST("/:id/retry", handlers.RetryWrongQuestion)
			wrong.GET("/patterns", handlers.AnalyzeWrongPatterns)
		}

		api.GET("/recommendations", handlers.GetRecommendations)
		api.GET("/study-plan", handlers.GetStudyPlan)
		api.GET("/quick-quiz", handlers.GetQuickQuiz)
		api.GET("/smart-goal", handlers.GetSmartDailyGoal)

		settings := api.Group("/settings")
		{
			settings.GET("", handlers.GetSettings)
			settings.PUT("", handlers.UpdateSettings)
			settings.GET("/export", handlers.ExportData)
			settings.POST("/clear", handlers.ClearData)
		}

		achievements := api.Group("/achievements")
		{
			achievements.GET("", handlers.GetAchievements)
			achievements.POST("/:id/unlock", handlers.UnlockAchievement)
		}

		profile := api.Group("/profile")
		{
			profile.GET("", handlers.GetProfile)
			profile.PUT("", handlers.UpdateProfile)
		}

		challenges := api.Group("/challenges")
		{
			challenges.GET("/today", handlers.GetTodayChallenges)
			challenges.PUT("/:id", handlers.UpdateChallengeProgress)
		}

		gaps := api.Group("/knowledge-gaps")
		{
			gaps.GET("", handlers.GetKnowledgeGaps)
			gaps.GET("/stats", handlers.GetKnowledgeGapStats)
			gaps.POST("", handlers.AddKnowledgeGaps)
			gaps.PUT("/:id/resolve", handlers.ResolveKnowledgeGap)
		}

		sprint := api.Group("/sprint")
		{
			sprint.GET("", handlers.GetActiveSprint)
			sprint.POST("", handlers.CreateSprint)
			sprint.GET("/report", handlers.GetSprintReport)
			sprint.DELETE("/:id", handlers.DeleteSprint)
		}

		sessions := api.Group("/sessions")
		{
			sessions.POST("", handlers.StartLearningSession)
			sessions.PUT("/:id/end", handlers.EndLearningSession)
			sessions.POST("/:id/items", handlers.AddSessionItem)
			sessions.GET("/:id/timeline", handlers.GetSessionTimeline)
			sessions.GET("/recent", handlers.GetRecentSessions)
		}

		pomodoro := api.Group("/pomodoro")
		{
			pomodoro.POST("/start", handlers.StartPomodoro)
			pomodoro.PUT("/:id/complete", handlers.CompletePomodoro)
			pomodoro.GET("/stats", handlers.GetPomodoroStats)
		}

		lp := api.Group("/learning-path")
		{
			lp.GET("", handlers.GetLearningPath)
			lp.POST("/nodes", handlers.CreateLearningPathNode)
			lp.PUT("/nodes/:id", handlers.UpdateLearningPathNode)
			lp.DELETE("/nodes/:id", handlers.DeleteLearningPathNode)
			lp.POST("/edges", handlers.CreateLearningPathEdge)
			lp.DELETE("/edges/:id", handlers.DeleteLearningPathEdge)
			lp.POST("/generate", handlers.AIGenerateLearningPath)
		}

		llmCfg := api.Group("/llm")
		{
			llmCfg.GET("/configs", handlers.GetLLMConfigs)
			llmCfg.POST("/configs", handlers.CreateLLMConfig)
			llmCfg.PUT("/configs/:id", handlers.UpdateLLMConfig)
			llmCfg.DELETE("/configs/:id", handlers.DeleteLLMConfig)
			llmCfg.POST("/test", handlers.TestLLMConfig)
		}
	}

	return r
}
