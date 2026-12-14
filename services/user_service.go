package services

import (
	"context"
	"fmt"
	"strings"

	"auth-assessment/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	DB *pgxpool.Pool
}

func (s *UserService) CreateUser(
	ctx context.Context,
	email, username, passwordHash string,
) (*models.User, error) {
	user := &models.User{}

	err := s.DB.QueryRow(ctx, `
		INSERT INTO users (id, email, username, password_hash, role)
		VALUES ($1, $2, $3, $4, 'user')
		RETURNING id, email, username, password_hash, role, created_at, updated_at
	`,
		uuid.New(),
		strings.ToLower(strings.TrimSpace(email)),
		strings.ToLower(strings.TrimSpace(username)),
		passwordHash,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) FindByLogin(
	ctx context.Context,
	login string,
) (*models.User, error) {
	user := &models.User{}
	err := s.DB.QueryRow(ctx, `
		SELECT id, email, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE LOWER(email) = $1 OR LOWER(username) = $1
		LIMIT 1
	`, strings.ToLower(strings.TrimSpace(login))).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}

func (s *UserService) FindByID(
	ctx context.Context,
	userID string,
) (*models.User, error) {
	user := &models.User{}

	err := s.DB.QueryRow(ctx, `
		SELECT id, email, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("find user by ID: %w", err)
	}

	return user, nil
}
func (s *UserService) EnsureAdmin(
	ctx context.Context,
	email string,
	username string,
	password string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))
	username = strings.ToLower(strings.TrimSpace(username))

	if email == "" || username == "" || password == "" {
		return fmt.Errorf("admin credentials must not be empty")
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Mencegah dua proses startup membuat admin bersamaan.
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(987654321)`)
	if err != nil {
		return err
	}

	var adminExists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM users WHERE role = 'admin'
		)
	`).Scan(&adminExists)
	if err != nil {
		return err
	}

	if adminExists {
		return tx.Commit(ctx)
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, username, password_hash, role)
		VALUES ($1, $2, $3, $4, 'admin')
	`, uuid.New(), email, username, passwordHash)
	if err != nil {
		return fmt.Errorf("failed to create admin: %w", err)
	}

	return tx.Commit(ctx)
}
func (s *UserService) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT
			u.id,
			u.email,
			u.username,
			u.role,
			EXISTS (
				SELECT 1
				FROM sessions s
				WHERE s.user_id = u.id
				AND s.revoked_at IS NULL
				AND s.expires_at > NOW()
			) AS is_online,
			u.created_at,
			u.updated_at
		FROM users u
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Username,
			&user.Role,
			&user.IsOnline,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
