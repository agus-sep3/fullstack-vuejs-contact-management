package model

// ResponseError represents an error response
type ResponseError struct {
	Status  int
	Message string
}

// Error returns the error message
func (e *ResponseError) Error() string {
	return e.Message
}