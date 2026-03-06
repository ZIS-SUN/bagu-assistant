package handlers

import (
	"bagu-assistant/backend/models"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetTodayChallenges(c *gin.Context) {
	today := time.Now().Format("2006-01-02")

	challenges, err := getChallengesByDate(today)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取每日挑战失败"})
		return
	}

	if len(challenges) == 0 {
		challenges, err = generateDailyChallenges(today)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "生成每日挑战失败"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": challenges})
}

func UpdateChallengeProgress(c *gin.Context) {
	id := c.Param("id")
	var challenge models.DailyChallenge
	if err := models.DB.First(&challenge, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "挑战不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取挑战失败"})
		return
	}

	var input struct {
		Progress int `json:"progress"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Progress < 0 {
		input.Progress = 0
	}
	challenge.Progress = input.Progress
	if challenge.Progress >= challenge.Target {
		challenge.Completed = true
	}
	if err := models.DB.Save(&challenge).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新挑战失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": challenge})
}

func generateDailyChallenges(date string) ([]models.DailyChallenge, error) {
	// Use deterministic randomness by date so concurrent requests choose the same templates.
	r := rand.New(rand.NewSource(dateSeed(date)))

	// Get a deterministic category list for category-specific challenge text.
	var cats []models.Category
	if err := models.DB.Order("id ASC").Find(&cats).Error; err != nil {
		return nil, err
	}
	catName := "Java基础"
	catName2 := "计算机网络"
	if len(cats) > 0 {
		catName = cats[r.Intn(len(cats))].Name
		if len(cats) > 1 {
			catName2 = cats[r.Intn(len(cats))].Name
		}
	}

	templates := []models.DailyChallenge{
		{
			Date:          date,
			ChallengeType: "category_focus",
			Description:   fmt.Sprintf("完成5道「%s」相关题目", catName),
			Target:        5,
			RewardExp:     20,
		},
		{
			Date:          date,
			ChallengeType: "score_target",
			Description:   "默写模式平均分达到75分",
			Target:        75,
			RewardExp:     25,
		},
		{
			Date:          date,
			ChallengeType: "review_all",
			Description:   "复习所有待复习题目",
			Target:        1,
			RewardExp:     30,
		},
		{
			Date:          date,
			ChallengeType: "speed_run",
			Description:   "闪卡模式完成10道题",
			Target:        10,
			RewardExp:     15,
		},
		{
			Date:          date,
			ChallengeType: "category_focus_2",
			Description:   fmt.Sprintf("完成3道「%s」相关题目", catName2),
			Target:        3,
			RewardExp:     15,
		},
		{
			Date:          date,
			ChallengeType: "pomodoro",
			Description:   "完成一个番茄钟专注时段",
			Target:        1,
			RewardExp:     20,
		},
	}

	// Randomly shuffle and pick 3
	r.Shuffle(len(templates), func(i, j int) {
		templates[i], templates[j] = templates[j], templates[i]
	})

	challenges := templates[:3]
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		for i := range challenges {
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "date"},
					{Name: "challenge_type"},
				},
				DoNothing: true,
			}).Create(&challenges[i]).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return getChallengesByDate(date)
}

func getChallengesByDate(date string) ([]models.DailyChallenge, error) {
	var challenges []models.DailyChallenge
	if err := models.DB.Where("date = ?", date).Order("id ASC").Find(&challenges).Error; err != nil {
		return nil, err
	}
	return challenges, nil
}

func dateSeed(date string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(date))
	return int64(h.Sum64())
}
