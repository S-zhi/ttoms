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
