package api

// ApiResponse is the standard API response structure
type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// NewSuccessResponse creates a success response
func NewSuccessResponse(data interface{}) ApiResponse {
	return ApiResponse{
		Success: true,
		Data:    data,
	}
}

// NewErrorResponse creates an error response
func NewErrorResponse(error string) ApiResponse {
	return ApiResponse{
		Success: false,
		Error:   error,
	}
}

// NewSuccessWithMetaResponse creates a success response with metadata
func NewSuccessWithMetaResponse(data interface{}, meta interface{}) ApiResponse {
	return ApiResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}
