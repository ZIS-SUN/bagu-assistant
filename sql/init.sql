CREATE DATABASE IF NOT EXISTS bagu_assistant DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE bagu_assistant;

CREATE TABLE IF NOT EXISTS categories (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id BIGINT UNSIGNED DEFAULT 0,
    icon VARCHAR(50) DEFAULT '',
    sort_order INT DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_categories_parent_name (parent_id, name),
    INDEX idx_parent_id (parent_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS questions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    category_id BIGINT UNSIGNED DEFAULT 0,
    title TEXT NOT NULL,
    answer LONGTEXT NOT NULL,
    difficulty TINYINT DEFAULT 1,
    tags VARCHAR(500) DEFAULT '',
    source VARCHAR(200) DEFAULT '',
    mastery_level TINYINT DEFAULT 0 COMMENT '0=未学 1=生疏 2=熟悉 3=掌握',
    next_review_at DATETIME DEFAULT NULL,
    review_interval INT DEFAULT 0 COMMENT '当前复习间隔(天)',
    ease_factor FLOAT DEFAULT 2.5 COMMENT 'SM-2 ease factor',
    review_count INT DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_category (category_id),
    INDEX idx_mastery (mastery_level),
    INDEX idx_next_review (next_review_at)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS learning_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    question_id BIGINT UNSIGNED NOT NULL,
    mode VARCHAR(20) NOT NULL COMMENT 'flashcard/writing/oral',
    user_answer LONGTEXT,
    ai_score INT DEFAULT 0,
    ai_feedback TEXT,
    mastery_level TINYINT DEFAULT 0,
    self_mastery_level TINYINT DEFAULT 0,
    final_mastery_level TINYINT DEFAULT 0,
    reviewed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    idempotency_hash VARCHAR(64) DEFAULT NULL,
    daily_goal_bonus INT DEFAULT 0,
    INDEX idx_question (question_id),
    INDEX idx_reviewed (reviewed_at),
    INDEX idx_final_mastery (final_mastery_level),
    UNIQUE KEY uk_learning_record_idempotency_hash (idempotency_hash)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS knowledge_articles (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    category_id BIGINT UNSIGNED DEFAULT 0,
    title VARCHAR(200) NOT NULL,
    content LONGTEXT NOT NULL,
    tags VARCHAR(500) DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_category (category_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS chat_sessions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(200) DEFAULT '新对话',
    question_id BIGINT UNSIGNED DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_created (created_at)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS chat_messages (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id BIGINT UNSIGNED NOT NULL,
    role VARCHAR(20) NOT NULL COMMENT 'user/assistant/system',
    content LONGTEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_session (session_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS user_settings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    setting_key VARCHAR(100) NOT NULL UNIQUE,
    setting_value TEXT,
    INDEX idx_key (setting_key)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS daily_challenges (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `date` VARCHAR(10) NOT NULL,
    challenge_type VARCHAR(50) NOT NULL,
    description VARCHAR(500) DEFAULT '',
    target INT DEFAULT 5,
    progress INT DEFAULT 0,
    reward_exp INT DEFAULT 20,
    completed TINYINT(1) DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_daily_challenges_date_type (`date`, challenge_type),
    INDEX idx_daily_challenges_date (`date`)
) ENGINE=InnoDB;

INSERT INTO user_settings (setting_key, setting_value) VALUES
    ('minimax_api_key', ''),
    ('daily_goal', '20'),
    ('default_mode', 'flashcard'),
    ('sound_enabled', 'true'),
    ('vibration_enabled', 'true')
ON DUPLICATE KEY UPDATE setting_key = setting_key;
