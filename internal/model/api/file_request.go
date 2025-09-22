package api

// swagger:parameters upload file
type UploadFileRequest struct {
	File        string `form:"file" validate:"required"`
	ParentID    string `form:"parent_id"`
	Permissions string `form:"permissions"`
}

// swagger:parameters list files
type ListFilesRequest struct {
	ParentID string `form:"parent_id"`
	Path     string `form:"path"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}
