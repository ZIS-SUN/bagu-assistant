package handlers

import (
	"bagu-assistant/backend/models"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Recommendation struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ActionURL   string `json:"action_url"`
	Priority    int    `json:"priority"`
}

func GetRecommendations(c *gin.Context) {
	var recs []Recommendation

	// 1. Weak categories (lowest mastery rate)
	type CatRate struct {
		CategoryID   uint    `json:"category_id"`
		CategoryName string  `json:"category_name"`
		Rate         float64 `json:"rate"`
	}
	var weakCats []CatRate
	models.DB.Raw(`
		SELECT q.category_id, c.name as category_name,
			IFNULL(SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q.id) * 100, 0) as rate
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE c.id IS NOT NULL
		GROUP BY q.category_id, c.name
		HAVING COUNT(q.id) >= 3
		ORDER BY rate ASC
		LIMIT 3
	`).Scan(&weakCats)

	for _, wc := range weakCats {
		if wc.Rate < 80 {
			recs = append(recs, Recommendation{
				Type:        "weak_category",
				Title:       wc.CategoryName + " 掌握率偏低",
				Description: "当前掌握率仅 " + formatRate(wc.Rate) + "%，建议重点复习",
				ActionURL:   "/learn?category_id=" + formatUint(wc.CategoryID),
				Priority:    1,
			})
		}
	}

	// 2. Due for review
	now := time.Now()
	var dueCount int64
	models.DB.Model(&models.Question{}).
		Where("next_review_at IS NOT NULL AND next_review_at <= ?", now).
		Count(&dueCount)
	if dueCount > 0 {
		recs = append(recs, Recommendation{
			Type:        "due_review",
			Title:       formatInt64(dueCount) + " 道题即将遗忘",
			Description: "根据间隔重复算法，这些题目需要复习以巩固记忆",
			ActionURL:   "/learn?mode=review",
			Priority:    0,
		})
	}

	// 3. Wrong questions
	var wrongCount int64
	models.DB.Model(&models.WrongQuestion{}).Where("resolved_at IS NULL").Count(&wrongCount)
	if wrongCount > 0 {
		recs = append(recs, Recommendation{
			Type:        "wrong_questions",
			Title:       formatInt64(wrongCount) + " 道错题待攻克",
			Description: "错题本中有未解决的题目，建议重新挑战",
			ActionURL:   "/wrong-book",
			Priority:    2,
		})
	}

	// 4. Unlearned high-difficulty questions
	var unlearnedHard int64
	models.DB.Model(&models.Question{}).
		Where("mastery_level = 0 AND difficulty >= 3").
		Count(&unlearnedHard)
	if unlearnedHard > 5 {
		recs = append(recs, Recommendation{
			Type:        "unlearned_hard",
			Title:       formatInt64(unlearnedHard) + " 道高难度题未学习",
			Description: "题库中还有较多高难度题目等待挑战",
			ActionURL:   "/learn?mode=unlearned",
			Priority:    3,
		})
	}

	// 5. Long-neglected categories (no review in 7+ days)
	type NeglectedCat struct {
		CategoryName string
		DaysSince    int
	}
	var neglected []NeglectedCat
	daysDiffExpr := models.DaysDiffFromNow("MAX(lr.reviewed_at)")
	models.DB.Raw(fmt.Sprintf(`
		SELECT c.name as category_name,
			%s as days_since
		FROM learning_records lr
		JOIN questions q ON q.id = lr.question_id
		JOIN categories c ON c.id = q.category_id
		GROUP BY c.id, c.name
		HAVING days_since >= 7
		ORDER BY days_since DESC
		LIMIT 2
	`, daysDiffExpr)).Scan(&neglected)
	for _, nc := range neglected {
		recs = append(recs, Recommendation{
			Type:        "neglected_category",
			Title:       fmt.Sprintf("已 %d 天没复习「%s」", nc.DaysSince, nc.CategoryName),
			Description: "长时间不复习会加速遗忘，建议尽快回顾",
			ActionURL:   "/learn",
			Priority:    1,
		})
	}

	// 6. Suggest Feynman mode for stuck questions (reviewed 3+ times but still mastery < 2)
	var stuckCount int64
	models.DB.Raw(`
		SELECT COUNT(DISTINCT q.id)
		FROM questions q
		WHERE q.review_count >= 3 AND q.mastery_level < 2
	`).Scan(&stuckCount)
	if stuckCount > 0 {
		recs = append(recs, Recommendation{
			Type:        "try_feynman",
			Title:       formatInt64(stuckCount) + " 道题反复学不会",
			Description: "试试费曼学习法，用「教别人」的方式深度理解",
			ActionURL:   "/learn",
			Priority:    2,
		})
	}

	// 7. Streak at risk: user has a streak but hasn't learned today
	var profile models.UserProfile
	if models.DB.First(&profile).Error == nil && profile.StreakDays > 0 {
		today := time.Now().Format("2006-01-02")
		if profile.LastActiveDate != today {
			recs = append(recs, Recommendation{
				Type:        "streak_at_risk",
				Title:       fmt.Sprintf("你的 %d 天连续学习记录即将中断", profile.StreakDays),
				Description: "今天还没学习，完成至少1道题保持连续记录",
				ActionURL:   "/learn",
				Priority:    0,
			})
		}
	}

	// 8. Mastery milestone: close to 80% mastery in a category
	type MilestoneCat struct {
		CategoryName string
		Rate         float64
		Remaining    int64
	}
	var milestones []MilestoneCat
	models.DB.Raw(`
		SELECT c.name as category_name,
			IFNULL(SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q.id) * 100, 0) as rate,
			COUNT(q.id) - SUM(CASE WHEN q.mastery_level >= 2 THEN 1 ELSE 0 END) as remaining
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE c.id IS NOT NULL
		GROUP BY q.category_id, c.name
		HAVING rate >= 60 AND rate < 80 AND remaining <= 5
		ORDER BY rate DESC
		LIMIT 1
	`).Scan(&milestones)
	for _, m := range milestones {
		recs = append(recs, Recommendation{
			Type:        "mastery_milestone",
			Title:       fmt.Sprintf("「%s」再掌握 %d 道题即达 80%%", m.CategoryName, m.Remaining),
			Description: "离里程碑只差一步，冲刺一下",
			ActionURL:   "/learn",
			Priority:    1,
		})
	}

	if recs == nil {
		recs = []Recommendation{}
	}

	c.JSON(http.StatusOK, gin.H{"data": recs})
}

type StudyPlanItem struct {
	QuestionID   uint   `json:"question_id"`
	Title        string `json:"title"`
	CategoryName string `json:"category_name"`
	Reason       string `json:"reason"`
	Priority     int    `json:"priority"`
}

func GetStudyPlan(c *gin.Context) {
	now := time.Now()
	var plan []StudyPlanItem

	// Phase 1: Due for review (highest priority)
	type ReviewQ struct {
		ID           uint
		Title        string
		CategoryName string
	}
	var reviewQs []ReviewQ
	models.DB.Raw(`
		SELECT q.id, q.title, IFNULL(c.name, '未分类') as category_name
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE q.next_review_at IS NOT NULL AND q.next_review_at <= ?
		ORDER BY q.next_review_at ASC
		LIMIT 10
	`, now).Scan(&reviewQs)
	for _, rq := range reviewQs {
		plan = append(plan, StudyPlanItem{
			QuestionID:   rq.ID,
			Title:        rq.Title,
			CategoryName: rq.CategoryName,
			Reason:       "即将遗忘，需要复习",
			Priority:     0,
		})
	}

	// Phase 2: Wrong questions retry
	var wrongQs []ReviewQ
	models.DB.Raw(`
		SELECT q.id, q.title, IFNULL(c.name, '未分类') as category_name
		FROM wrong_questions wq
		JOIN questions q ON q.id = wq.question_id
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE wq.resolved_at IS NULL
		ORDER BY wq.last_score ASC
		LIMIT 5
	`).Scan(&wrongQs)
	for _, wq := range wrongQs {
		plan = append(plan, StudyPlanItem{
			QuestionID:   wq.ID,
			Title:        wq.Title,
			CategoryName: wq.CategoryName,
			Reason:       "错题重练",
			Priority:     1,
		})
	}

	// Phase 3: Weak category new questions
	var weakNewQs []ReviewQ
	models.DB.Raw(`
		SELECT q.id, q.title, IFNULL(c.name, '未分类') as category_name
		FROM questions q
		LEFT JOIN categories c ON q.category_id = c.id
		WHERE q.mastery_level = 0
		AND q.category_id IN (
			SELECT sub.category_id FROM (
				SELECT q2.category_id,
					IFNULL(SUM(CASE WHEN q2.mastery_level >= 2 THEN 1 ELSE 0 END) / COUNT(q2.id) * 100, 0) as rate
				FROM questions q2
				GROUP BY q2.category_id
				HAVING rate < 60
				ORDER BY rate ASC
				LIMIT 3
			) sub
		)
		ORDER BY q.difficulty ASC
		LIMIT 5
	`).Scan(&weakNewQs)
	for _, nq := range weakNewQs {
		plan = append(plan, StudyPlanItem{
			QuestionID:   nq.ID,
			Title:        nq.Title,
			CategoryName: nq.CategoryName,
			Reason:       "薄弱分类新题",
			Priority:     2,
		})
	}

	if plan == nil {
		plan = []StudyPlanItem{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  plan,
		"total": len(plan),
		"summary": gin.H{
			"review_count":   len(reviewQs),
			"wrong_count":    len(wrongQs),
			"new_count":      len(weakNewQs),
		},
	})
}

func formatRate(r float64) string {
	return fmt.Sprintf("%.0f", r)
}

func formatUint(n uint) string {
	return fmt.Sprintf("%d", n)
}

func formatInt64(n int64) string {
	return fmt.Sprintf("%d", n)
}
