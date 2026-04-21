package sqlite

func getUserSql() string {
	return `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100) DEFAULT '',
    email VARCHAR(100) DEFAULT '',
    is_admin INTEGER NOT NULL DEFAULT 0,
    totp_secret VARCHAR(255) DEFAULT '',
    two_factor_enabled INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
}

func getCreateDefaultUserSql(username, password string, is_admin bool) (string, []interface{}) {
	adminValue := 0
	if is_admin {
		adminValue = 1
	}
	sql := "INSERT INTO users (username, password, is_admin) VALUES (?, ?, ?)"
	return sql, []interface{}{username, password, adminValue}
}
