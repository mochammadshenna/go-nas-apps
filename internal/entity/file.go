package entity

import (
    "database/sql"
)

// File represents a file in the NAS system
type File struct {
	BaseEntity
	Name         string         `json:"name" db:"name" validate:"required"`
	Path         string         `json:"path" db:"path" validate:"required"`
	Size         int64          `json:"size" db:"size"`
	MimeType     string         `json:"mime_type" db:"mime_type"`
	Hash         string         `json:"hash" db:"hash"`
	IsDirectory  bool           `json:"is_directory" db:"is_directory"`
	ParentID     sql.NullString `json:"parent_id" db:"parent_id"`
	OwnerID      string         `json:"owner_id" db:"owner_id"`
	Permissions  string         `json:"permissions" db:"permissions"`
	DownloadURL  sql.NullString `json:"download_url" db:"download_url"`
	ThumbnailURL sql.NullString `json:"thumbnail_url" db:"thumbnail_url"`
}

// FilePermissions constants
const (
	FilePermissionPrivate = "private"
	FilePermissionPublic  = "public"
	FilePermissionShared  = "shared"
)

// IsImage checks if file is an image
func (f *File) IsImage() bool {
	return len(f.MimeType) > 0 && (f.MimeType[:5] == "image")
}

// IsVideo checks if file is a video
func (f *File) IsVideo() bool {
	return len(f.MimeType) > 0 && (f.MimeType[:5] == "video")
}

// IsAudio checks if file is audio
func (f *File) IsAudio() bool {
	return len(f.MimeType) > 0 && (f.MimeType[:5] == "audio")
}

// GetExtension returns file extension
func (f *File) GetExtension() string {
	// Implementation would extract from name
	return ""
}
