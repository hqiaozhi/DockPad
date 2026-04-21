package mysql

import "fmt"

func getUserSql() string {
	return `
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码',
    nickname VARCHAR(100) DEFAULT '' COMMENT '昵称',
    email VARCHAR(100) DEFAULT '' COMMENT '邮箱',
    is_admin TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否管理员：0-否，1-是',
    totp_secret VARCHAR(255) DEFAULT '' COMMENT 'TOTP密钥',
    two_factor_enabled TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否开启双因素认证：0-否，1-是',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';
`
}

func getCreateDefaultUserSql(username, password string, is_admin bool) string {
	adminValue := 0
	if is_admin {
		adminValue = 1
	}
	sql := fmt.Sprintf("INSERT INTO users (username, password, is_admin) VALUES ('%s', '%s', %d);", username, password, adminValue)
	return sql
}

func GetCategorySql() string {
	return `
CREATE TABLE IF NOT EXISTS category (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) NOT NULL COMMENT '分类名称，如：Golang、C++、Vue3、React',
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '分类编码',
    parent_id BIGINT UNSIGNED DEFAULT 0 COMMENT '父分类ID，0表示顶级分类',
    sort INT UNSIGNED DEFAULT 0 COMMENT '排序权重',
    is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用：0-禁用，1-启用',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_parent_id (parent_id),
    INDEX idx_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题库分类表';
`
}

func GetQuestionBankSql() string {
	return `
CREATE TABLE IF NOT EXISTS question_bank (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '题库名称，如：Go基础面试题、Vue3实战题库',
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '题库编码',
    category_id BIGINT UNSIGNED NOT NULL COMMENT '所属分类ID',
    description TEXT COMMENT '题库描述',
    question_count INT UNSIGNED DEFAULT 0 COMMENT '题目数量',
    is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用：0-禁用，1-启用',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_category_id (category_id),
    INDEX idx_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题库表';
`
}

func GetQuestionSql() string {
	return `
CREATE TABLE IF NOT EXISTS question (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    question_bank_id BIGINT UNSIGNED NOT NULL COMMENT '所属题库ID',
    type TINYINT UNSIGNED NOT NULL COMMENT '题目类型：1-单选题，2-多选题，3-判断题，4-简答题，5-算法题',
    title TEXT NOT NULL COMMENT '题目内容',
    answer TEXT COMMENT '正确答案，简答题和算法题需要填写',
    analysis TEXT COMMENT '题目解析',
    difficulty TINYINT UNSIGNED DEFAULT 1 COMMENT '难度等级：1-简单，2-中等，3-困难',
    score INT UNSIGNED DEFAULT 10 COMMENT '分值',
    is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用：0-禁用，1-启用',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_question_bank_id (question_bank_id),
    INDEX idx_type (type),
    INDEX idx_difficulty (difficulty)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题目表';
`
}

func GetQuestionOptionSql() string {
	return `
CREATE TABLE IF NOT EXISTS question_option (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    question_id BIGINT UNSIGNED NOT NULL COMMENT '所属题目ID',
    option_label VARCHAR(10) NOT NULL COMMENT '选项标签，如：A、B、C、D',
    option_content TEXT NOT NULL COMMENT '选项内容',
    is_correct TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否为正确答案：0-否，1-是',
    sort INT UNSIGNED DEFAULT 0 COMMENT '排序',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_question_id (question_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题目选项表';
`
}

func GetPracticeRecordSql() string {
	return `
CREATE TABLE IF NOT EXISTS practice_record (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    question_id BIGINT UNSIGNED NOT NULL COMMENT '题目ID',
    question_bank_id BIGINT UNSIGNED NOT NULL COMMENT '题库ID',
    answer TEXT COMMENT '用户答案',
    is_correct TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否正确：0-否，1-是',
    time_spent INT UNSIGNED DEFAULT 0 COMMENT '答题耗时（秒）',
    ip_address VARCHAR(45) DEFAULT '' COMMENT 'IP地址',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '答题时间',
    INDEX idx_user_id (user_id),
    INDEX idx_question_id (question_id),
    INDEX idx_question_bank_id (question_bank_id),
    INDEX idx_user_question (user_id, question_id),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='刷题记录表';
`
}

func GetWrongQuestionSql() string {
	return `
CREATE TABLE IF NOT EXISTS wrong_question (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    question_id BIGINT UNSIGNED NOT NULL COMMENT '错题ID',
    question_bank_id BIGINT UNSIGNED NOT NULL COMMENT '题库ID',
    wrong_answer TEXT COMMENT '错误答案',
    correct_answer TEXT COMMENT '正确答案',
    wrong_count INT UNSIGNED DEFAULT 1 COMMENT '错误次数',
    is_resolved TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否已掌握：0-否，1-是',
    last_wrong_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '最后一次错误时间',
    resolved_at DATETIME DEFAULT NULL COMMENT '掌握时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '首次加入错题本时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_user_question (user_id, question_id),
    INDEX idx_user_id (user_id),
    INDEX idx_is_resolved (is_resolved),
    INDEX idx_user_resolved (user_id, is_resolved)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='错题本表';
`
}

func GetFavoriteQuestionSql() string {
	return `
CREATE TABLE IF NOT EXISTS favorite_question (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    question_id BIGINT UNSIGNED NOT NULL COMMENT '题目ID',
    question_bank_id BIGINT UNSIGNED NOT NULL COMMENT '题库ID',
    note TEXT COMMENT '收藏备注',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '收藏时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_user_question (user_id, question_id),
    INDEX idx_user_id (user_id),
    INDEX idx_question_id (question_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='收藏题目表';
`
}
