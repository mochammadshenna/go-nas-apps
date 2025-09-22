package service

import (
	"context"
    "fmt"
    "time"

	"go-nas-apps/internal/entity"
	"go-nas-apps/internal/repository"
	"go-nas-apps/internal/util/cache"
	"go-nas-apps/internal/util/exception"
    "go-nas-apps/internal/util/exceptioncode"

    // "github.com/google/uuid"
)

// FileService interface defines file service operations
type FileService interface {
	UploadFile(ctx context.Context, name, path, ownerID string, size int64, isDirectory bool) (*entity.File, error)
	GetFileByID(ctx context.Context, id string) (*entity.File, error)
	ListFilesByParent(ctx context.Context, parentID string, limit, offset int) ([]*entity.File, error)
	DeleteFile(ctx context.Context, id string) error
}

// fileService implements FileService
type fileService struct {
	fileRepo repository.FileRepository
	cache    cache.RedisCache
}

// NewFileService creates a new file service
func NewFileService(fileRepo repository.FileRepository, cache cache.RedisCache) FileService {
	return &fileService{
		fileRepo: fileRepo,
		cache:    cache,
	}
}

// UploadFile uploads a file
func (s *fileService) UploadFile(ctx context.Context, name, path, ownerID string, size int64, isDirectory bool) (*entity.File, error) {
	// Check if file already exists
	if !isDirectory {
		if _, err := s.fileRepo.GetByPath(ctx, path); err == nil {
			return nil, exception.NewCustomError(exceptioncode.CodeValidationError, "file already exists")
		}
	}

	// Create file entity
	file := &entity.File{
		Name:        name,
		Path:        path,
		Size:        size,
		MimeType:    getMimeType(name),
		Hash:        generateFileHash(name, size), // Simplified
		IsDirectory: isDirectory,
		OwnerID:     ownerID,
		Permissions: entity.FilePermissionPrivate,
	}

	file.BeforeCreate("system") // In real app, get from context

	// Create file
	if err := s.fileRepo.Create(ctx, file); err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache file
	cacheKey := fmt.Sprintf("file:%s", file.ID)
	if err := s.cache.Set(ctx, cacheKey, file, 30*time.Minute); err != nil {
		// Log error but don't fail
	}

	// Clear parent directory cache
	if err := s.cache.DeletePattern(ctx, "files:parent:*"); err != nil {
		// Log error but don't fail
	}

	return file, nil
}

// GetFileByID gets file by ID
func (s *fileService) GetFileByID(ctx context.Context, id string) (*entity.File, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("file:%s", id)
    var file entity.File
    err := s.cache.Get(ctx, cacheKey, &file)

	if err == nil {
		return &file, nil
	}

    // Get from database
    dbFile, err := s.fileRepo.GetByID(ctx, id)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache the result
    if err := s.cache.Set(ctx, cacheKey, dbFile, 30*time.Minute); err != nil {
		// Log error but don't fail
	}

    return dbFile, nil
}

// ListFilesByParent lists files by parent directory
func (s *fileService) ListFilesByParent(ctx context.Context, parentID string, limit, offset int) ([]*entity.File, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("files:parent:%s:%d:%d", parentID, limit, offset)
	var files []*entity.File
	err := s.cache.Get(ctx, cacheKey, &files)

	if err == nil {
		return files, nil
	}

	// Get from database
	files, err = s.fileRepo.ListByParent(ctx, parentID, limit, offset)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, files, 10*time.Minute); err != nil {
		// Log error but don't fail
	}

	return files, nil
}

// DeleteFile deletes a file
func (s *fileService) DeleteFile(ctx context.Context, id string) error {
	// Get file first
    _, err := s.fileRepo.GetByID(ctx, id)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	// Delete file
	if err := s.fileRepo.Delete(ctx, id); err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	// Clear cache
	cacheKey := fmt.Sprintf("file:%s", id)
	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		// Log error but don't fail
	}

	// Clear parent directory cache
	if err := s.cache.DeletePattern(ctx, "files:parent:*"); err != nil {
		// Log error but don't fail
	}

	return nil
}

// Helper functions

func getMimeType(filename string) string {
	// Simplified MIME type detection
	if filename == "" {
		return "application/octet-stream"
	}
	// In real app, use a proper MIME type detection library
	return "application/octet-stream"
}

func generateFileHash(name string, size int64) string {
	// Simplified hash generation
	return fmt.Sprintf("hash_%s_%d", name, size)
}
