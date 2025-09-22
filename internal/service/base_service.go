package service

// BaseService interface defines common service operations
type BaseService interface {
	Validate() error
}

// baseService provides common service functionality
type baseService struct{}

// NewBaseService creates a new base service
func NewBaseService() BaseService {
	return &baseService{}
}

// Validate provides basic validation (can be overridden)
func (s *baseService) Validate() error {
	// Base validation logic
	return nil
}
