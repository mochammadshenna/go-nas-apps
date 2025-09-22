package repository

import (
	"context"
	"database/sql"

	"go-nas-apps/internal/entity"
    "go-nas-apps/internal/app/database"
	"go-nas-apps/internal/util/exception"
)

// UserRepository interface defines user repository operations
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*entity.User, error)
}

// userRepository implements UserRepository
type userRepository struct {
	BaseRepository
}

// NewUserRepository creates a new user repository
func NewUserRepository(db database.Q) UserRepository {
	return &userRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// Create creates a new user
func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (id, username, email, password, full_name, phone, status, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.GetDB().ExecContext(ctx, query,
		user.ID, user.Username, user.Email, user.Password, user.FullName,
		user.Phone, user.Status, user.Role, user.CreatedAt, user.UpdatedAt,
	)

	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	return nil
}

// GetByID gets user by ID
func (r *userRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	query := `
		SELECT id, username, email, full_name, picture, phone, status, role, created_at, updated_at
		FROM users WHERE id = $1
	`

	user := &entity.User{}
	var picture sql.NullString
	err := r.GetDB().QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.FullName, &picture,
		&user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	user.Picture = picture

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.ErrUserNotFound
		}
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return user, nil
}

// GetByEmail gets user by email
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `
		SELECT id, username, email, full_name, picture, phone, status, role, created_at, updated_at
		FROM users WHERE email = $1
	`

	user := &entity.User{}
	var picture sql.NullString
	err := r.GetDB().QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.FullName, &picture,
		&user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	user.Picture = picture

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.ErrUserNotFound
		}
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return user, nil
}

// GetByUsername gets user by username
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := `
		SELECT id, username, email, full_name, picture, phone, status, role, created_at, updated_at
		FROM users WHERE username = $1
	`

	user := &entity.User{}
	var picture sql.NullString
	err := r.GetDB().QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.FullName, &picture,
		&user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	user.Picture = picture

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.ErrUserNotFound
		}
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return user, nil
}

// Update updates user information
func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users
		SET full_name = $1, phone = $2, updated_at = $3
		WHERE id = $4
	`

	result, err := r.GetDB().ExecContext(ctx, query, user.FullName, user.Phone, user.UpdatedAt, user.ID)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return exception.ErrUserNotFound
	}

	return nil
}

// Delete deletes a user
func (r *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.GetDB().ExecContext(ctx, query, id)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return exception.ErrUserNotFound
	}

	return nil
}

// List lists users with pagination
func (r *userRepository) List(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	query := `
		SELECT id, username, email, full_name, picture, phone, status, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.GetDB().QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		user := &entity.User{}
		var picture sql.NullString
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.FullName, &picture,
			&user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, exception.TranslatePostgresError(ctx, err)
		}
		user.Picture = picture
		users = append(users, user)
	}

	return users, nil
}
