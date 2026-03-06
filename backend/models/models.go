package models

import (
	"time"

	"gorm.io/gorm"
)

var DB *gorm.DB

type Category struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:100;not null;uniqueIndex:uk_categories_parent_name,priority:2"`
	ParentID  uint      `json:"parent_id" gorm:"default:0;uniqueIndex:uk_categories_parent_name,priority:1"`
	Icon      string    `json:"icon" gorm:"size:50"`
	SortOrder int       `json:"sort_order" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
}

type Question struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	CategoryID     uint       `json:"category_id" gorm:"index"`
	Title          string     `json:"title" gorm:"type:text;not null"`
	Answer         string     `json:"answer" gorm:"type:text;not null"`
	Difficulty     int        `json:"difficulty" gorm:"default:1"`
	Tags           string     `json:"tags" gorm:"size:500"`
	Source         string     `json:"source" gorm:"size:200"`
	MasteryLevel   int        `json:"mastery_level" gorm:"default:0;index"`
	NextReviewAt   *time.Time `json:"next_review_at" gorm:"index"`
	ReviewInterval int        `json:"review_interval" gorm:"default:0"`
	EaseFactor     float64    `json:"ease_factor" gorm:"default:2.5"`
	ReviewCount    int        `json:"review_count" gorm:"default:0"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Category       *Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

type LearningRecord struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	QuestionID        uint      `json:"question_id" gorm:"index;not null"`
	Mode              string    `json:"mode" gorm:"size:20;not null;index:idx_learning_mode_reviewed,priority:1"`
	UserAnswer        string    `json:"user_answer" gorm:"type:text"`
	AIScore           int       `json:"ai_score" gorm:"default:0"`
	AIFeedback        string    `json:"ai_feedback" gorm:"type:text"`
	MasteryLevel      int       `json:"mastery_level" gorm:"default:0"`
	SelfMasteryLevel  int       `json:"self_mastery_level" gorm:"default:0"`
	FinalMasteryLevel int       `json:"final_mastery_level" gorm:"default:0;index"`
	ReviewedAt        time.Time `json:"reviewed_at" gorm:"index;index:idx_learning_mode_reviewed,priority:2"`
	IdempotencyHash   *string   `json:"-" gorm:"size:64;uniqueIndex:uk_learning_record_idempotency_hash"`
	DailyGoalBonus    int       `json:"-" gorm:"default:0"`
	Question          *Question `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

type KnowledgeArticle struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	CategoryID uint      `json:"category_id" gorm:"index"`
	Title      string    `json:"title" gorm:"size:200;not null"`
	Content    string    `json:"content" gorm:"type:text;not null"`
	Tags       string    `json:"tags" gorm:"size:500"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Category   *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

type ChatSession struct {
	ID         uint          `json:"id" gorm:"primaryKey"`
	Title      string        `json:"title" gorm:"size:200;default:新对话"`
	QuestionID uint          `json:"question_id" gorm:"default:0"`
	CreatedAt  time.Time     `json:"created_at"`
	Messages   []ChatMessage `json:"messages,omitempty" gorm:"foreignKey:SessionID"`
}

type ChatMessage struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	SessionID uint      `json:"session_id" gorm:"index;not null"`
	Role      string    `json:"role" gorm:"size:20;not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
}

type UserSetting struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	SettingKey   string `json:"setting_key" gorm:"size:100;uniqueIndex"`
	SettingValue string `json:"setting_value" gorm:"type:text"`
}

type UserProfile struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Level          int       `json:"level" gorm:"default:1"`
	TotalExp       int       `json:"total_exp" gorm:"default:0"`
	StreakDays     int       `json:"streak_days" gorm:"default:0"`
	LastActiveDate string    `json:"last_active_date" gorm:"size:10"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Achievement struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	BadgeName  string     `json:"badge_name" gorm:"size:100;not null"`
	BadgeDesc  string     `json:"badge_desc" gorm:"size:500"`
	BadgeIcon  string     `json:"badge_icon" gorm:"size:50"`
	Rarity     string     `json:"rarity" gorm:"size:20;default:普通"`
	Condition  string     `json:"condition" gorm:"size:200"`
	UnlockedAt *time.Time `json:"unlocked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type DailyChallenge struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Date          string    `json:"date" gorm:"size:10;not null;uniqueIndex:uk_daily_challenges_date_type,priority:1"`
	ChallengeType string    `json:"challenge_type" gorm:"size:50;not null;uniqueIndex:uk_daily_challenges_date_type,priority:2"`
	Description   string    `json:"description" gorm:"size:500"`
	Target        int       `json:"target" gorm:"default:5"`
	Progress      int       `json:"progress" gorm:"default:0"`
	RewardExp     int       `json:"reward_exp" gorm:"default:20"`
	Completed     bool      `json:"completed" gorm:"default:false"`
	CreatedAt     time.Time `json:"created_at"`
}

type WrongQuestion struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	QuestionID     uint       `json:"question_id" gorm:"index;not null"`
	LastUserAnswer string     `json:"last_user_answer" gorm:"type:text"`
	LastAIFeedback string     `json:"last_ai_feedback" gorm:"type:text"`
	LastScore      int        `json:"last_score" gorm:"default:0"`
	AddedAt        time.Time  `json:"added_at"`
	ResolvedAt     *time.Time `json:"resolved_at" gorm:"index"`
	Question       *Question  `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

type PomodoroRecord struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	DurationMinutes int        `json:"duration_minutes" gorm:"default:25"`
	Completed       bool       `json:"completed" gorm:"default:false;index:idx_pomodoro_completed_started,priority:1"`
	StartedAt       time.Time  `json:"started_at" gorm:"index:idx_pomodoro_completed_started,priority:2"`
	EndedAt         *time.Time `json:"ended_at"`
}

type LLMConfig struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Provider      string    `json:"provider" gorm:"size:50;not null"`
	APIKeyEncrypt string    `json:"-" gorm:"column:api_key_encrypt;type:text"`
	ModelName     string    `json:"model_name" gorm:"size:100;not null"`
	Scene         string    `json:"scene" gorm:"size:50;not null;index"`
	IsDefault     bool      `json:"is_default" gorm:"default:false"`
	BaseURL       string    `json:"base_url" gorm:"size:500"`
	DisplayName   string    `json:"display_name" gorm:"size:100"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// KnowledgeGap tracks specific knowledge points a user hasn't mastered
type KnowledgeGap struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	QuestionID uint       `json:"question_id" gorm:"index;not null"`
	GapPoint   string     `json:"gap_point" gorm:"size:500;not null"`
	Source     string     `json:"source" gorm:"size:50;default:ai_grade"`
	ResolvedAt *time.Time `json:"resolved_at" gorm:"index"`
	CreatedAt  time.Time  `json:"created_at"`
	Question   *Question  `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

// LearningSession tracks a complete learning session with detailed timeline
type LearningSession struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	Mode           string     `json:"mode" gorm:"size:20;not null"`
	TotalQuestions int        `json:"total_questions" gorm:"default:0"`
	CorrectCount   int        `json:"correct_count" gorm:"default:0"`
	TotalExp       int        `json:"total_exp" gorm:"default:0"`
	DurationSec    int        `json:"duration_sec" gorm:"default:0"`
	StartedAt      time.Time  `json:"started_at"`
	EndedAt        *time.Time `json:"ended_at"`
}

// SessionItem records each question answered within a learning session
type SessionItem struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	SessionID    uint      `json:"session_id" gorm:"index;not null"`
	QuestionID   uint      `json:"question_id" gorm:"index;not null"`
	UserAnswer   string    `json:"user_answer" gorm:"type:text"`
	AIScore      int       `json:"ai_score" gorm:"default:0"`
	MasteryLevel int       `json:"mastery_level" gorm:"default:0"`
	TimeSec      int       `json:"time_sec" gorm:"default:0"`
	ExpGained    int       `json:"exp_gained" gorm:"default:0"`
	AnsweredAt   time.Time `json:"answered_at"`
	Question     *Question `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

// SprintPlan represents an exam sprint countdown plan
type SprintPlan struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:200;not null"`
	Direction string    `json:"direction" gorm:"size:100"`
	ExamDate  string    `json:"exam_date" gorm:"size:10;not null"`
	DailyGoal int       `json:"daily_goal" gorm:"default:30"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
}

// SprintDay records the plan and progress for each day in a sprint
type SprintDay struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	SprintID    uint   `json:"sprint_id" gorm:"index;not null"`
	DayNumber   int    `json:"day_number" gorm:"not null"`
	Date        string `json:"date" gorm:"size:10;not null;index"`
	Focus       string `json:"focus" gorm:"size:200"`
	TargetCount int    `json:"target_count" gorm:"default:10"`
	DoneCount   int    `json:"done_count" gorm:"default:0"`
	Completed   bool   `json:"completed" gorm:"default:false"`
}

// LearningPathNode represents a knowledge node in the learning path graph
type LearningPathNode struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	Description string    `json:"description" gorm:"size:500"`
	CategoryID  *uint     `json:"category_id" gorm:"index"`
	PosX        float64   `json:"pos_x" gorm:"default:0"`
	PosY        float64   `json:"pos_y" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	Category    *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

// LearningPathEdge represents a prerequisite relationship between nodes
type LearningPathEdge struct {
	ID       uint              `json:"id" gorm:"primaryKey"`
	FromID   uint              `json:"from_id" gorm:"index;not null"`
	ToID     uint              `json:"to_id" gorm:"index;not null"`
	FromNode *LearningPathNode `json:"from_node,omitempty" gorm:"foreignKey:FromID"`
	ToNode   *LearningPathNode `json:"to_node,omitempty" gorm:"foreignKey:ToID"`
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Category{},
		&Question{},
		&LearningRecord{},
		&KnowledgeArticle{},
		&ChatSession{},
		&ChatMessage{},
		&UserSetting{},
		&UserProfile{},
		&Achievement{},
		&DailyChallenge{},
		&WrongQuestion{},
		&PomodoroRecord{},
		&LLMConfig{},
		&LearningPathNode{},
		&LearningPathEdge{},
		&KnowledgeGap{},
		&LearningSession{},
		&SessionItem{},
		&SprintPlan{},
		&SprintDay{},
	)
}
