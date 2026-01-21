package utils

import (
	"errors"
	"net/http"

	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
	v10 "github.com/go-playground/validator/v10"
)

// SuccessResponse handles all success scenariose
func SuccessResponse(c *gin.Context, status int, message string, data any) {
	response := gin.H{
		"message": message,
	}

	// Add data if provided and not nil
	if data != nil {
		response["data"] = data
	}

	c.JSON(status, response)
}

// ErrorResponse handles all error scenarios
func ErrorResponse(c *gin.Context, status int, message string, details ...string) {
	response := gin.H{
		"error": message,
	}

	// Add details if provided
	if len(details) > 0 && details[0] != "" {
		response["details"] = details[0]
	}

	c.JSON(status, response)
}

// ErrorValidationResponse handles validation errors with auto message extraction
func ErrorValidationResponse(c *gin.Context, err error) {
	var message string
	var details interface{}

	// Check for custom ValidationError first
	if customErr, ok := err.(*validator.ValidationError); ok {
		message = customErr.Message.Error()
		details = customErr.Errors // Field-specific errors map
	} else if validationErrors, ok := err.(v10.ValidationErrors); ok {
		// Fallback for standard go-playground validator
		firstError := validationErrors[0]
		message = firstError.Error()
		details = err.Error()
	} else {
		message = "Validation failed"
		details = err.Error()
	}

	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"message": message,
		"errors":  details,
	})
}

// ResponseServiceError handles service errors with fallback
func ResponseServiceError(c *gin.Context, err error, fallbackMessage string) {
	var utilsErr *Error
	if errors.As(err, &utilsErr) {
		ErrorResponse(c, utilsErr.Code, utilsErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, fallbackMessage)
}

// PaginationResponse handles paginated data responses generically
func PaginationResponse[T any](c *gin.Context, paginatedData *PaginatedResult[T]) {
	var response gin.H

	response = gin.H{
		"data": paginatedData.GetData(),
		"meta": gin.H{
			"total":       paginatedData.GetTotal(),
			"page":        paginatedData.GetPage(),
			"limit":       paginatedData.GetLimit(),
			"total_pages": paginatedData.GetPages(),
		},
	}

	c.JSON(http.StatusOK, response)
}
