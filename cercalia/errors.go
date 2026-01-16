// Package cercalia provides a Go client for the Cercalia geolocation API.
package cercalia

import "fmt"

// CercaliaError represents an error returned by the Cercalia API.
// It contains an error code and a human-readable message.
type CercaliaError struct {
	// Code is the Cercalia error code (e.g., "30006" for no candidates found).
	Code string `json:"@id"`
	// Message is the human-readable error description.
	Message string `json:"value"`
}

// Error implements the error interface.
func (e *CercaliaError) Error() string {
	return fmt.Sprintf("cercalia error [%s]: %s", e.Code, e.Message)
}

// IsNotFoundError returns true if this error indicates no results were found.
// Error code 30006 means "No candidates found" in Cercalia API.
func (e *CercaliaError) IsNotFoundError() bool {
	return e.Code == "30006"
}

// Common Cercalia error codes.
const (
	// ErrCodeNoResults indicates no candidates/results were found.
	ErrCodeNoResults = "30006"
	// ErrCodeInvalidKey indicates an invalid API key.
	ErrCodeInvalidKey = "10001"
	// ErrCodeMissingParam indicates a required parameter is missing.
	ErrCodeMissingParam = "20001"
)
