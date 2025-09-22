package api

import (
	"time"
)

// swagger:response file detail response
type FileDetailResponse struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	Size         int64      `json:"size"`
	MimeType     string     `json:"mime_type"`
	Hash         string     `json:"hash"`
	IsDirectory  bool       `json:"is_directory"`
	ParentID     *string    `json:"parent_id,omitempty"`
	OwnerID      string     `json:"owner_id"`
	Permissions  string     `json:"permissions"`
	DownloadURL  *string    `json:"download_url,omitempty"`
	ThumbnailURL *string    `json:"thumbnail_url,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// swagger:response files list response
type ListFilesResponse struct {
	Files []FileDetailResponse `json:"files"`
	Total int64                `json:"total"`
	Limit int                  `json:"limit"`
	Offset int                 `json:"offset"`
}
