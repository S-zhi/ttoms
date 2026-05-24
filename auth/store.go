package auth

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	UserID       string
	Email        string
	PasswordHash string
	DisplayName  string
	Role         string
	Status       int
	Credits      int
	CreatedAt    int64
	UpdatedAt    int64
}

type UserStore struct {
	db *sql.DB
}

func NewUserStore(dsn string) (*UserStore, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &UserStore{db: db}, nil
}

func (s *UserStore) DB() *sql.DB { return s.db }

func (s *UserStore) CreateUser(userID, email, passwordHash, displayName string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT INTO users (user_id, email, password_hash, display_name, role, status, credits, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'user', 1, 100, ?, ?)`,
		userID, email, passwordHash, displayName, now, now,
	)
	return err
}

func (s *UserStore) GetByEmail(email string) (*User, error) {
	row := s.db.QueryRow(
		`SELECT user_id, email, password_hash, display_name, role, status, credits, created_at, updated_at
		 FROM users WHERE email = ?`, email,
	)
	var u User
	if err := row.Scan(&u.UserID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Status, &u.Credits, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (s *UserStore) GetByID(userID string) (*User, error) {
	row := s.db.QueryRow(
		`SELECT user_id, email, password_hash, display_name, role, status, credits, created_at, updated_at
		 FROM users WHERE user_id = ?`, userID,
	)
	var u User
	if err := row.Scan(&u.UserID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Status, &u.Credits, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (s *UserStore) SaveRefreshToken(tokenHash, userID string, expiresAt int64) error {
	_, err := s.db.Exec(
		`INSERT INTO refresh_tokens (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		tokenHash, userID, expiresAt, time.Now().Unix(),
	)
	return err
}

func (s *UserStore) RevokeRefreshTokens(userID string) error {
	_, err := s.db.Exec(`UPDATE refresh_tokens SET revoked = 1 WHERE user_id = ?`, userID)
	return err
}

func (s *UserStore) ValidateRefreshToken(tokenHash string) (string, error) {
	row := s.db.QueryRow(
		`SELECT user_id FROM refresh_tokens WHERE token_hash = ? AND revoked = 0 AND expires_at > ?`,
		tokenHash, time.Now().Unix(),
	)
	var userID string
	if err := row.Scan(&userID); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("invalid or expired refresh token")
		}
		return "", err
	}
	return userID, nil
}

func (s *UserStore) ValidateAndUseInviteCode(code string, userID string) error {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM invite_codes WHERE code = ?`, code).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("邀请码无效")
	}
	_, err = s.db.Exec(
		`UPDATE invite_codes SET used_by = ?, used_at = ? WHERE code = ?`,
		userID, time.Now().Unix(), code,
	)
	return err
}

func (s *UserStore) ExecuteSchema() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			user_id       VARCHAR(64)  NOT NULL PRIMARY KEY,
			email         VARCHAR(255) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			display_name  VARCHAR(128) NOT NULL DEFAULT '',
			role          VARCHAR(32)  NOT NULL DEFAULT 'user',
			status        TINYINT      NOT NULL DEFAULT 1,
			credits       INT          NOT NULL DEFAULT 100,
			created_at    BIGINT       NOT NULL,
			updated_at    BIGINT       NOT NULL,
			UNIQUE KEY uk_email (email)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create users table: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS refresh_tokens (
			id           BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
			token_hash   VARCHAR(128) NOT NULL,
			user_id      VARCHAR(64)  NOT NULL,
			revoked      TINYINT      NOT NULL DEFAULT 0,
			expires_at   BIGINT       NOT NULL,
			created_at   BIGINT       NOT NULL,
			UNIQUE KEY uk_token_hash (token_hash),
			INDEX idx_user_id (user_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create refresh_tokens table: %w", err)
	}

	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS invite_codes (
			id         BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
			code       VARCHAR(64)  NOT NULL,
			used_by    VARCHAR(64)  DEFAULT NULL,
			used_at    BIGINT       DEFAULT NULL,
			created_at BIGINT       NOT NULL,
			UNIQUE KEY uk_code (code)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("create invite_codes table: %w", err)
	}

	return nil
}

func (s *UserStore) SeedDefault() error {
	if err := s.ExecuteSchema(); err != nil {
		return err
	}

	now := time.Now().Unix()
	hash, err := HashPassword("admin123")
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.db.Exec(
		`INSERT INTO users (user_id, email, password_hash, display_name, role, status, credits, created_at, updated_at)
		 VALUES (?, ?, ?, 'Admin', 'admin', 1, 999999, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   password_hash = VALUES(password_hash),
		   role          = 'admin',
		   status        = 1,
		   credits       = 999999,
		   updated_at    = VALUES(updated_at)`,
		"seed-admin-001", "admin@btoms.com", hash, now, now,
	)
	if err != nil {
		return fmt.Errorf("upsert admin: %w", err)
	}

	codes := []string{"BTMS-ADMIN-2026", "BTMS-DEMO-2026", "BTMS-DEV-2026"}
	for _, c := range codes {
		_, err = s.db.Exec(
			`INSERT IGNORE INTO invite_codes (code, created_at) VALUES (?, ?)`,
			c, now,
		)
		if err != nil {
			return fmt.Errorf("insert invite code %s: %w", c, err)
		}
	}

	testAccounts := []struct {
		userID   string
		email    string
		password string
		name     string
		role     string
		credits  int
	}{
		{"seed-admin-002", "demo@btoms.dev", "demo123", "Demo Admin", "admin", 999999},
		{"seed-user-001", "user1@btoms.com", "user123", "User One", "user", 5},
		{"seed-user-002", "user2@btoms.com", "user123", "User Two", "user", 5},
	}
	for _, a := range testAccounts {
		hash, err2 := HashPassword(a.password)
		if err2 != nil {
			return fmt.Errorf("hash password for %s: %w", a.email, err2)
		}
		_, err2 = s.db.Exec(
			`INSERT INTO users (user_id, email, password_hash, display_name, role, status, credits, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE credits=VALUES(credits), role=VALUES(role), password_hash=VALUES(password_hash), status=1`,
			a.userID, a.email, hash, a.name, a.role, a.credits, now, now,
		)
		if err2 != nil {
			return fmt.Errorf("insert user %s: %w", a.email, err2)
		}
	}

	return nil
}

func (s *UserStore) DeductCredit(userID string) (bool, error) {
	result, err := s.db.Exec(
		`UPDATE users SET credits = credits - 1, updated_at = ? WHERE user_id = ? AND credits > 0`,
		time.Now().Unix(), userID,
	)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}
