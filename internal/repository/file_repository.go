package repository

import (
	"context"
	"database/sql"

	"go-nas-apps/internal/entity"
    "go-nas-apps/internal/app/database"
	"go-nas-apps/internal/util/exception"
)

// FileRepository interface defines file repository operations
type FileRepository interface {
	Create(ctx context.Context, file *entity.File) error
	GetByID(ctx context.Context, id string) (*entity.File, error)
	GetByPath(ctx context.Context, path string) (*entity.File, error)
	ListByParent(ctx context.Context, parentID string, limit, offset int) ([]*entity.File, error)
	Update(ctx context.Context, file *entity.File) error
	Delete(ctx context.Context, id string) error
}

// fileRepository implements FileRepository
type fileRepository struct {
	BaseRepository
}

// NewFileRepository creates a new file repository
func NewFileRepository(db database.Q) FileRepository {
	return &fileRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// Create creates a new file
func (r *fileRepository) Create(ctx context.Context, file *entity.File) error {
	query := `
		INSERT INTO files (id, name, path, size, mime_type, hash, is_directory, parent_id, owner_id, permissions, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := r.GetDB().ExecContext(ctx, query,
		file.ID, file.Name, file.Path, file.Size, file.MimeType, file.Hash,
		file.IsDirectory, file.ParentID, file.OwnerID, file.Permissions,
		file.CreatedAt, file.UpdatedAt,
	)

	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	return nil
}

// GetByID gets file by ID
func (r *fileRepository) GetByID(ctx context.Context, id string) (*entity.File, error) {
	query := `
		SELECT id, name, path, size, mime_type, hash, is_directory, parent_id, owner_id, permissions, created_at, updated_at
		FROM files WHERE id = $1
	`

	file := &entity.File{}
	err := r.GetDB().QueryRowContext(ctx, query, id).Scan(
		&file.ID, &file.Name, &file.Path, &file.Size, &file.MimeType, &file.Hash,
		&file.IsDirectory, &file.ParentID, &file.OwnerID, &file.Permissions,
		&file.CreatedAt, &file.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.ErrFileNotFound
		}
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return file, nil
}

// GetByPath gets file by path
func (r *fileRepository) GetByPath(ctx context.Context, path string) (*entity.File, error) {
	query := `
		SELECT id, name, path, size, mime_type, hash, is_directory, parent_id, owner_id, permissions, created_at, updated_at
		FROM files WHERE path = $1
	`

	file := &entity.File{}
	err := r.GetDB().QueryRowContext(ctx, query, path).Scan(
		&file.ID, &file.Name, &file.Path, &file.Size, &file.MimeType, &file.Hash,
		&file.IsDirectory, &file.ParentID, &file.OwnerID, &file.Permissions,
		&file.CreatedAt, &file.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, exception.ErrFileNotFound
		}
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return file, nil
}

// ListByParent lists files by parent directory
func (r *fileRepository) ListByParent(ctx context.Context, parentID string, limit, offset int) ([]*entity.File, error) {
	query := `
		SELECT id, name, path, size, mime_type, hash, is_directory, parent_id, owner_id, permissions, created_at, updated_at
		FROM files
		WHERE parent_id = $1
		ORDER BY name ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.GetDB().QueryContext(ctx, query, parentID, limit, offset)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}
	defer rows.Close()

	var files []*entity.File
	for rows.Next() {
		file := &entity.File{}
		err := rows.Scan(
			&file.ID, &file.Name, &file.Path, &file.Size, &file.MimeType, &file.Hash,
			&file.IsDirectory, &file.ParentID, &file.OwnerID, &file.Permissions,
			&file.CreatedAt, &file.UpdatedAt,
		)
		if err != nil {
			return nil, exception.TranslatePostgresError(ctx, err)
		}
		files = append(files, file)
	}

	return files, nil
}

// Update updates file information
func (r *fileRepository) Update(ctx context.Context, file *entity.File) error {
	query := `
		UPDATE files
		SET name = $1, path = $2, size = $3, updated_at = $4
		WHERE id = $5
	`

	result, err := r.GetDB().ExecContext(ctx, query, file.Name, file.Path, file.Size, file.UpdatedAt, file.ID)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return exception.ErrFileNotFound
	}

	return nil
}

// Delete deletes a file
func (r *fileRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM files WHERE id = $1`

	result, err := r.GetDB().ExecContext(ctx, query, id)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return exception.ErrFileNotFound
	}

	return nil
}
