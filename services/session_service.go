package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const SessionDuration = 7 * 24 * time.Hour

type SessionService struct {
	DB *pgxpool.Pool
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func hashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *SessionService) CreateSession(
	ctx context.Context,
	userID string,
) (string, error) {
	token, err := generateSessionToken()
	if err != nil {
		return "", err
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	// Lock the user row to prevent simultaneous logins
	// from exceeding the two-session limit.
	var lockedUserID string
	err = tx.QueryRow(ctx,
		`SELECT id FROM users WHERE id = $1 FOR UPDATE`,
		userID,
	).Scan(&lockedUserID)

	if err != nil {
		return "", err
	}

	var activeCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM sessions
		WHERE user_id = $1
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
	`, userID).Scan(&activeCount)

	if err != nil {
		return "", err
	}

	// Revoke the oldest active sessions until fewer than two remain.
	for activeCount >= 2 {
		var oldestID string

		err = tx.QueryRow(ctx, `
			SELECT id
			FROM sessions
			WHERE user_id = $1
			  AND revoked_at IS NULL
			  AND expires_at > NOW()
			ORDER BY created_at ASC, id ASC
			LIMIT 1
		`, userID).Scan(&oldestID)

		if err != nil {
			return "", err
		}

		_, err = tx.Exec(ctx, `
			UPDATE sessions
			SET revoked_at = NOW()
			WHERE id = $1
		`, oldestID)

		if err != nil {
			return "", err
		}

		activeCount--
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)
	`,
		uuid.New(),
		userID,
		hashSessionToken(token),
		time.Now().Add(SessionDuration),
	)

	if err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return token, nil
}

func (s *SessionService) GetUserByToken(
	ctx context.Context,
	token string,
) (string, error) {
	var userID string

	err := s.DB.QueryRow(ctx, `
		SELECT user_id
		FROM sessions
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
	`, hashSessionToken(token)).Scan(&userID)

	if err != nil {
		return "", fmt.Errorf("invalid or expired session: %w", err)
	}

	return userID, nil
}

func (s *SessionService) RevokeSession(
	ctx context.Context,
	token string,
) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
	`, hashSessionToken(token))

	return err
}

func (s *SessionService) RevokeAllUserSessions(
	ctx context.Context,
	userID string,
) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE user_id = $1
		  AND revoked_at IS NULL
	`, userID)

	return err
}
