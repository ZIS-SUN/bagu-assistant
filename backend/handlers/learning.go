package handlers

import (
	"bagu-assistant/backend/config"
	"bagu-assistant/backend/models"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/mattn/go-sqlite3"
	"gorm.io/gorm"
)

type RecordInput struct {
	QuestionID   uint   `json:"question_id" binding:"required"`
	Mode         string `json:"mode" binding:"required,oneof=flashcard writing oral interview feynman"`
	UserAnswer   string `json:"user_answer"`
	AIScore      int    `json:"ai_score" binding:"min=0,max=100"`
	AIFeedback   string `json:"ai_feedback"`
	MasteryLevel int    `json:"mastery_level" binding:"min=0,max=3"`
}

var (
	errLearningQuestionNotFound   = errors.New("learning_question_not_found")
	errLearningDuplicateRequestID = errors.New("learning_duplicate_request_id")
)

type learningRequestError struct {
	status  int
	message string
	cause   error
}

func (e *learningRequestError) Error() string {
	return e.message
}

func (e *learningRequestError) Unwrap() error {
	return e.cause
}

func CreateLearningRecord(c *gin.Context) {
	var input RecordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idempotencyHash := buildIdempotencyHash(c.GetHeader("Idempotency-Key"))
	if idempotencyHash != nil {
		existing, err := getLearningRecordByIdempotencyHash(models.DB, *idempotencyHash)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{"data": existing, "daily_goal_bonus": existing.DailyGoalBonus})
			return
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取幂等记录失败"})
			return
		}
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	dailyGoalBonus := 0
	record := models.LearningRecord{}

	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		var question models.Question
		if err := tx.Clauses(models.ForUpdate()).
			Preload("Category").
			First(&question, input.QuestionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errLearningQuestionNotFound
			}
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "查询题目失败",
				cause:   err,
			}
		}

		record = models.LearningRecord{
			QuestionID:        input.QuestionID,
			Mode:              input.Mode,
			UserAnswer:        input.UserAnswer,
			AIScore:           input.AIScore,
			AIFeedback:        input.AIFeedback,
			MasteryLevel:      input.MasteryLevel,
			SelfMasteryLevel:  input.MasteryLevel,
			FinalMasteryLevel: calcFinalMastery(input.MasteryLevel, input.AIScore),
			ReviewedAt:        now,
			IdempotencyHash:   idempotencyHash,
		}
		if err := tx.Create(&record).Error; err != nil {
			if idempotencyHash != nil && isDuplicateKeyError(err) {
				return errLearningDuplicateRequestID
			}
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "保存学习记录失败",
				cause:   err,
			}
		}

		finalMastery := record.FinalMasteryLevel
		if err := updateSM2Tx(tx, &question, input.QuestionID, finalMastery, now); err != nil {
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "更新复习计划失败",
				cause:   err,
			}
		}

		if err := syncWrongQuestionTx(tx, input, finalMastery, now); err != nil {
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "更新错题状态失败",
				cause:   err,
			}
		}

		challengeExp, err := syncDailyChallengesTx(tx, today, input, &question, now)
		if err != nil {
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "更新挑战进度失败",
				cause:   err,
			}
		}

		dailyGoalBonus, err = calcDailyGoalBonusTx(tx, now)
		if err != nil {
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "统计今日学习数据失败",
				cause:   err,
			}
		}

		if err := addExpToProfileTx(tx, challengeExp+dailyGoalBonus); err != nil {
			return &learningRequestError{
				status:  http.StatusInternalServerError,
				message: "更新用户经验失败",
				cause:   err,
			}
		}

		if dailyGoalBonus > 0 {
			if err := tx.Model(&record).Update("daily_goal_bonus", dailyGoalBonus).Error; err != nil {
				return &learningRequestError{
					status:  http.StatusInternalServerError,
					message: "更新用户经验失败",
					cause:   err,
				}
			}
			record.DailyGoalBonus = dailyGoalBonus
		}

		return nil
	}); err != nil {
		if errors.Is(err, errLearningDuplicateRequestID) && idempotencyHash != nil {
			existing, getErr := getLearningRecordByIdempotencyHash(models.DB, *idempotencyHash)
			if getErr == nil {
				c.JSON(http.StatusOK, gin.H{"data": existing, "daily_goal_bonus": existing.DailyGoalBonus})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取幂等记录失败"})
			return
		}
		if errors.Is(err, errLearningQuestionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "题目不存在"})
			return
		}
		var reqErr *learningRequestError
		if errors.As(err, &reqErr) {
			c.JSON(reqErr.status, gin.H{"error": reqErr.message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存学习记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": record, "daily_goal_bonus": dailyGoalBonus})
}

func buildIdempotencyHash(rawKey string) *string {
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(key))
	hash := hex.EncodeToString(sum[:])
	return &hash
}

func getLearningRecordByIdempotencyHash(db *gorm.DB, hash string) (models.LearningRecord, error) {
	var record models.LearningRecord
	if err := db.Where("idempotency_hash = ?", hash).First(&record).Error; err != nil {
		return models.LearningRecord{}, err
	}
	return record, nil
}

func isDuplicateKeyError(err error) bool {
	if config.IsSQLite() {
		var sqliteErr sqlite3.Error
		return errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
	}
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func calcFinalMastery(inputMastery, aiScore int) int {
	finalMastery := inputMastery
	if aiScore <= 0 {
		return finalMastery
	}
	aiMastery := 0
	switch {
	case aiScore >= 80:
		aiMastery = 3
	case aiScore >= 60:
		aiMastery = 2
	default:
		aiMastery = 1
	}
	fused := 0.4*float64(inputMastery) + 0.6*float64(aiMastery)
	finalMastery = int(math.Round(fused))
	if finalMastery > 3 {
		finalMastery = 3
	}
	return finalMastery
}

func syncWrongQuestionTx(tx *gorm.DB, input RecordInput, finalMastery int, now time.Time) error {
	// Truly failed: mastery 0 or score < 50.
	if finalMastery == 0 || (input.AIScore > 0 && input.AIScore < 50) {
		var existing models.WrongQuestion
		result := tx.Clauses(models.ForUpdate()).
			Where("question_id = ? AND resolved_at IS NULL", input.QuestionID).
			First(&existing)
		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return tx.Create(&models.WrongQuestion{
					QuestionID:     input.QuestionID,
					LastUserAnswer: input.UserAnswer,
					LastAIFeedback: input.AIFeedback,
					LastScore:      input.AIScore,
					AddedAt:        now,
				}).Error
			}
			return result.Error
		}
		existing.LastUserAnswer = input.UserAnswer
		existing.LastAIFeedback = input.AIFeedback
		existing.LastScore = input.AIScore
		return tx.Save(&existing).Error
	}

	if finalMastery >= 2 {
		return tx.Model(&models.WrongQuestion{}).
			Where("question_id = ? AND resolved_at IS NULL", input.QuestionID).
			Update("resolved_at", &now).Error
	}

	return nil
}

func syncDailyChallengesTx(tx *gorm.DB, today string, input RecordInput, question *models.Question, now time.Time) (int, error) {
	dayStart, dayEnd := dayBounds(now)

	var challenges []models.DailyChallenge
	if err := tx.Clauses(models.ForUpdate()).
		Where("date = ? AND completed = false", today).
		Find(&challenges).Error; err != nil {
		return 0, err
	}

	challengeExp := 0
	for i := range challenges {
		ch := &challenges[i]
		updated := false
		switch ch.ChallengeType {
		case "category_focus", "category_focus_2":
			if question.Category != nil && containsCategoryName(ch.Description, question.Category.Name) {
				ch.Progress++
				updated = true
			}
		case "speed_run":
			if input.Mode == "flashcard" {
				ch.Progress++
				updated = true
			}
		case "score_target":
			if input.Mode == "writing" && input.AIScore > 0 {
				var avgScore float64
				if err := tx.Model(&models.LearningRecord{}).
					Where("reviewed_at >= ? AND reviewed_at < ? AND mode = ? AND ai_score > 0", dayStart, dayEnd, "writing").
					Select("IFNULL(AVG(ai_score), 0)").
					Scan(&avgScore).Error; err != nil {
					return 0, err
				}
				ch.Progress = int(math.Round(avgScore))
				updated = true
			}
		case "review_all":
			var dueCount int64
			if err := tx.Model(&models.Question{}).
				Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
				Count(&dueCount).Error; err != nil {
				return 0, err
			}
			if dueCount == 0 {
				ch.Progress = ch.Target
				updated = true
			}
		}

		if !updated {
			continue
		}

		wasCompleted := ch.Completed
		if ch.Progress >= ch.Target {
			ch.Completed = true
		}
		if err := tx.Save(ch).Error; err != nil {
			return 0, err
		}
		if ch.Completed && !wasCompleted && ch.RewardExp > 0 {
			challengeExp += ch.RewardExp
		}
	}

	return challengeExp, nil
}

func calcDailyGoalBonusTx(tx *gorm.DB, now time.Time) (int, error) {
	var dailyGoalSetting models.UserSetting
	dailyGoal := 20
	if err := tx.Where("setting_key = ?", "daily_goal").First(&dailyGoalSetting).Error; err == nil {
		if g, convErr := strconv.Atoi(dailyGoalSetting.SettingValue); convErr == nil && g > 0 {
			dailyGoal = g
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	var todayTotal int64
	dayStart, dayEnd := dayBounds(now)
	if err := tx.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ? AND reviewed_at < ?", dayStart, dayEnd).
		Count(&todayTotal).Error; err != nil {
		return 0, err
	}
	if int(todayTotal) == dailyGoal {
		return 15, nil
	}

	return 0, nil
}

func addExpToProfileTx(tx *gorm.DB, expGain int) error {
	if expGain <= 0 {
		return nil
	}

	var profile models.UserProfile
	if err := tx.Clauses(models.ForUpdate()).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	profile.TotalExp += expGain
	profile.Level = calcLevel(profile.TotalExp)
	return tx.Save(&profile).Error
}

func containsCategoryName(description, catName string) bool {
	return strings.Contains(description, catName)
}

func updateSM2(questionID uint, masteryLevel int) error {
	return models.DB.Transaction(func(tx *gorm.DB) error {
		var q models.Question
		if err := tx.Clauses(models.ForUpdate()).First(&q, questionID).Error; err != nil {
			return err
		}
		return updateSM2Tx(tx, &q, questionID, masteryLevel, time.Now())
	})
}

func updateSM2Tx(tx *gorm.DB, q *models.Question, questionID uint, masteryLevel int, now time.Time) error {
	if q == nil {
		return errors.New("question is nil")
	}

	q.MasteryLevel = masteryLevel
	q.ReviewCount++

	quality := float64(masteryLevel)
	switch masteryLevel {
	case 3: // 掌握 → SM2 quality 5 (perfect)
		quality = 5
	case 2: // 熟悉 → SM2 quality 4 (correct with hesitation)
		quality = 4
	case 1: // 生疏 → SM2 quality 2 (correct but difficult)
		quality = 2
	default: // 未学 → SM2 quality 0 (complete failure)
		quality = 0
	}

	ef := q.EaseFactor + (0.1 - (5-quality)*(0.08+(5-quality)*0.02))

	// Time decay: if long time since last review, reduce ease factor
	if q.NextReviewAt != nil {
		daysSinceExpected := now.Sub(*q.NextReviewAt).Hours() / 24
		if daysSinceExpected > 7 {
			decay := daysSinceExpected * 0.01
			if decay > 0.3 {
				decay = 0.3
			}
			ef -= decay
		}
	}

	// Confidence bonus: 3+ consecutive correct answers accelerate interval
	confidenceBonus := 1.0
	if masteryLevel >= 2 && q.ReviewCount >= 3 {
		var recentRecords []models.LearningRecord
		if err := tx.Where("question_id = ?", questionID).
			Order("reviewed_at DESC").Limit(3).Find(&recentRecords).Error; err != nil {
			return err
		}
		allCorrect := len(recentRecords) >= 3
		for _, r := range recentRecords {
			recordFinalMastery := r.FinalMasteryLevel
			// Legacy fallback: before dual-track fields existed, final mastery can be reconstructed.
			if r.FinalMasteryLevel == 0 && r.SelfMasteryLevel == 0 {
				recordFinalMastery = calcFinalMastery(r.MasteryLevel, r.AIScore)
			}
			if recordFinalMastery < 2 {
				allCorrect = false
				break
			}
		}
		if allCorrect {
			confidenceBonus = 1.2
		}
	}

	if ef < 1.3 {
		ef = 1.3
	}
	q.EaseFactor = ef

	var interval int
	switch {
	case masteryLevel <= 1:
		interval = 1
	case q.ReviewCount == 1:
		interval = 1
	case q.ReviewCount == 2:
		interval = 6
	default:
		interval = int(math.Round(float64(q.ReviewInterval) * ef * confidenceBonus))
	}
	if interval > 30 {
		interval = 30
	}
	q.ReviewInterval = interval

	nextReview := now.AddDate(0, 0, interval)
	q.NextReviewAt = &nextReview

	return tx.Save(q).Error
}

func GetLearningRecords(c *gin.Context) {
	var records []models.LearningRecord
	query := models.DB.Preload("Question")

	if qid := c.Query("question_id"); qid != "" {
		query = query.Where("question_id = ?", qid)
	}

	if err := query.Order("reviewed_at DESC").Limit(100).Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取学习记录失败"})
		return
	}
	if records == nil {
		records = []models.LearningRecord{}
	}
	c.JSON(http.StatusOK, gin.H{"data": records})
}

func GetStats(c *gin.Context) {
	now := time.Now()
	today := now.Format("2006-01-02")
	dayStart, dayEnd := dayBounds(now)

	var totalQuestions int64
	models.DB.Model(&models.Question{}).Count(&totalQuestions)

	var masteryStats []struct {
		MasteryLevel int   `json:"mastery_level"`
		Count        int64 `json:"count"`
	}
	models.DB.Model(&models.Question{}).
		Select("mastery_level, COUNT(*) as count").
		Group("mastery_level").
		Find(&masteryStats)

	var todayCount int64
	models.DB.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ? AND reviewed_at < ?", dayStart, dayEnd).
		Count(&todayCount)

	var dueCount int64
	models.DB.Model(&models.Question{}).
		Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
		Count(&dueCount)

	// streak calculation: single query to get distinct learning dates
	streak := 0
	oneYearAgo := now.AddDate(-1, 0, 0)
	var dates []string
	models.DB.Model(&models.LearningRecord{}).
		Select("DISTINCT DATE(reviewed_at) as d").
		Where("reviewed_at >= ?", oneYearAgo).
		Order("d DESC").
		Pluck("d", &dates)
	dateSet := make(map[string]struct{}, len(dates))
	for _, d := range dates {
		dateSet[d] = struct{}{}
	}

	startDate := ""
	if _, ok := dateSet[today]; ok {
		startDate = today
	} else {
		yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
		if _, ok := dateSet[yesterday]; ok {
			startDate = yesterday
		}
	}

	if startDate != "" {
		cursor, err := time.Parse("2006-01-02", startDate)
		if err == nil {
			for {
				key := cursor.Format("2006-01-02")
				if _, ok := dateSet[key]; !ok {
					break
				}
				streak++
				cursor = cursor.AddDate(0, 0, -1)
			}
		}
	}

	// category mastery for radar
	type CatMastery struct {
		CategoryName string  `json:"category_name"`
		Total        int64   `json:"total"`
		Mastered     int64   `json:"mastered"`
		Rate         float64 `json:"rate"`
	}
	var catMasteries []CatMastery
	rows, err := models.DB.Raw(`
		SELECT c.name as category_name,
			COUNT(q.id) as total,
			SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) as mastered
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE c.id IS NOT NULL
		GROUP BY c.id, c.name
	`).Rows()
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var cm CatMastery
			if err := rows.Scan(&cm.CategoryName, &cm.Total, &cm.Mastered); err != nil {
				continue
			}
			if cm.Total > 0 {
				cm.Rate = float64(cm.Mastered) / float64(cm.Total) * 100
			}
			catMasteries = append(catMasteries, cm)
		}
	}
	if catMasteries == nil {
		catMasteries = []CatMastery{}
	}

	// daily learning counts for last 30 days
	type DailyCount struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var dailyCounts []DailyCount
	models.DB.Raw(`
		SELECT DATE(reviewed_at) as date, COUNT(*) as count
		FROM learning_records
		WHERE reviewed_at >= ?
		GROUP BY DATE(reviewed_at)
		ORDER BY date ASC
	`, now.AddDate(0, 0, -30)).Scan(&dailyCounts)

	// heatmap data: 365 days of daily learning counts
	var heatmapData []DailyCount
	models.DB.Raw(`
		SELECT DATE(reviewed_at) as date, COUNT(*) as count
		FROM learning_records
		WHERE reviewed_at >= ?
		GROUP BY DATE(reviewed_at)
		ORDER BY date ASC
	`, oneYearAgo).Scan(&heatmapData)
	if heatmapData == nil {
		heatmapData = []DailyCount{}
	}

	// forgetting curve data: for each mastery level, avg days since last review
	type ForgettingPoint struct {
		DaysSinceReview int     `json:"days_since_review"`
		RetentionRate   float64 `json:"retention_rate"`
	}
	var forgettingCurve []ForgettingPoint
	daysDiffExpr := models.DaysDiffFromNow("lr.reviewed_at")
	models.DB.Raw(fmt.Sprintf(`
		SELECT
			%s as days_since_review,
			AVG(CASE WHEN q.mastery_level >= 2 THEN 1.0 ELSE 0.0 END) * 100 as retention_rate
		FROM learning_records lr
		JOIN questions q ON lr.question_id = q.id
		WHERE lr.reviewed_at >= ?
		GROUP BY days_since_review
		ORDER BY days_since_review ASC
	`, daysDiffExpr), now.AddDate(0, 0, -30)).Scan(&forgettingCurve)
	if forgettingCurve == nil {
		forgettingCurve = []ForgettingPoint{}
	}

	// Next review time
	var nextReview *time.Time
	models.DB.Model(&models.Question{}).
		Where("next_review_at IS NOT NULL AND next_review_at > ?", now).
		Select("MIN(next_review_at)").
		Scan(&nextReview)

	// Weekly average (last 7 days)
	var weeklyTotal int64
	models.DB.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ?", now.AddDate(0, 0, -7)).
		Count(&weeklyTotal)
	weeklyAvg := float64(weeklyTotal) / 7.0

	c.JSON(http.StatusOK, gin.H{
		"total_questions":  totalQuestions,
		"mastery_stats":    masteryStats,
		"today_count":      todayCount,
		"due_count":        dueCount,
		"streak":           streak,
		"category_mastery": catMasteries,
		"daily_counts":     dailyCounts,
		"heatmap_data":     heatmapData,
		"forgetting_curve": forgettingCurve,
		"next_review_at":   nextReview,
		"weekly_avg":       math.Round(weeklyAvg*10) / 10,
	})
}

func GetWeeklyReport(c *gin.Context) {
	generateReport(c, 7)
}

func GetMonthlyReport(c *gin.Context) {
	generateReport(c, 30)
}

func generateReport(c *gin.Context, days int) {
	now := time.Now()
	start := now.AddDate(0, 0, -days)

	var totalLearned int64
	models.DB.Model(&models.LearningRecord{}).
		Where("reviewed_at >= ?", start).
		Count(&totalLearned)

	dailyAvg := float64(0)
	if days > 0 {
		dailyAvg = float64(totalLearned) / float64(days)
	}

	// mastery rate change
	var currentMastered int64
	models.DB.Model(&models.Question{}).Where("mastery_level >= 2").Count(&currentMastered)
	var totalQuestions int64
	models.DB.Model(&models.Question{}).Count(&totalQuestions)
	currentRate := float64(0)
	if totalQuestions > 0 {
		currentRate = float64(currentMastered) / float64(totalQuestions) * 100
	}

	// top 5 weak categories
	type WeakCategory struct {
		CategoryID   uint    `json:"category_id"`
		CategoryName string  `json:"category_name"`
		Rate         float64 `json:"rate"`
	}
	var weakCategories []WeakCategory
	models.DB.Raw(`
		SELECT c.id as category_id,
			c.name as category_name,
			IFNULL(SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q.id) * 100, 0) as rate
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE c.id IS NOT NULL
		GROUP BY c.id, c.name
		ORDER BY rate ASC
		LIMIT 5
	`).Scan(&weakCategories)
	if weakCategories == nil {
		weakCategories = []WeakCategory{}
	}

	// AI score average
	var avgScore float64
	models.DB.Model(&models.LearningRecord{}).
		Where("ai_score > 0 AND reviewed_at >= ?", start).
		Select("IFNULL(AVG(ai_score), 0)").
		Scan(&avgScore)

	c.JSON(http.StatusOK, gin.H{
		"period":           days,
		"total_learned":    totalLearned,
		"daily_average":    math.Round(dailyAvg*10) / 10,
		"mastery_rate":     math.Round(currentRate*10) / 10,
		"weak_categories":  weakCategories,
		"ai_score_average": math.Round(avgScore*10) / 10,
	})
}
