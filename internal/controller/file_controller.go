package controller

import (
    "go-nas-apps/internal/service"

    "github.com/gin-gonic/gin"
)

// FileController handles file-related HTTP requests
type FileController struct {
	*BaseController
	fileService service.FileService
}

// NewFileController creates a new file controller
func NewFileController(fileService service.FileService) *FileController {
	return &FileController{
		BaseController: &BaseController{},
		fileService:    fileService,
	}
}

// @Summary Upload File
// @Description Upload a file to the NAS
// @Tags File
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param parent_id formData string false "Parent directory ID"
// @Success 201 {object} api.ApiResponse{data=entity.File}
// @Failure 400 {object} api.ApiResponse
// @Failure 500 {object} api.ApiResponse
// @Router /api/files/upload [post]
// @Security BearerAuth
func (fc *FileController) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		fc.SendValidationError(c, "No file provided")
		return
	}

	parentID := c.PostForm("parent_id")
	if parentID == "" {
		parentID = "root"
	}

	// In a real implementation, you would:
	// 1. Save the file to disk
	// 2. Generate proper hash
	// 3. Set correct MIME type

	fileEntity, err := fc.fileService.UploadFile(c.Request.Context(), file.Filename, file.Filename, "user123", file.Size, false)
	if err != nil {
		fc.SendInternalServerError(c, "Failed to upload file")
		return
	}

	fc.SendCreatedResponse(c, fileEntity)
}

// @Summary Get File by ID
// @Description Get file details by ID
// @Tags File
// @Accept json
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} api.ApiResponse{data=entity.File}
// @Failure 404 {object} api.ApiResponse
// @Router /api/files/{id} [get]
// @Security BearerAuth
func (fc *FileController) GetFileByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		fc.SendValidationError(c, "File ID is required")
		return
	}

	file, err := fc.fileService.GetFileByID(c.Request.Context(), id)
	if err != nil {
		fc.SendNotFoundError(c, "File not found")
		return
	}

	fc.SendSuccessResponse(c, file)
}

// @Summary List Files
// @Description List files in a directory
// @Tags File
// @Accept json
// @Produce json
// @Param parent_id query string false "Parent directory ID"
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} api.ApiResponse{data=[]entity.File}
// @Router /api/files [get]
// @Security BearerAuth
func (fc *FileController) ListFiles(c *gin.Context) {
    parentID := c.Query("parent_id")
    if parentID == "" {
        parentID = "root"
    }

    limit := parseInt(c.Query("limit"), 10)
    offset := parseInt(c.Query("offset"), 0)

	files, err := fc.fileService.ListFilesByParent(c.Request.Context(), parentID, limit, offset)
	if err != nil {
		fc.SendInternalServerError(c, "Failed to list files")
		return
	}

	fc.SendSuccessResponse(c, files)
}

// @Summary Delete File
// @Description Delete a file
// @Tags File
// @Accept json
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} api.ApiResponse
// @Failure 404 {object} api.ApiResponse
// @Router /api/files/{id} [delete]
// @Security BearerAuth
func (fc *FileController) DeleteFile(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		fc.SendValidationError(c, "File ID is required")
		return
	}

	if err := fc.fileService.DeleteFile(c.Request.Context(), id); err != nil {
		fc.SendInternalServerError(c, "Failed to delete file")
		return
	}

	fc.SendSuccessResponse(c, gin.H{"message": "File deleted successfully"})
}

