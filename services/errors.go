// services/refresh.go (or services/errors.go)
package services

import "fmt"

// ExternalAPIError is a custom error type used to indicate a failure
// when attempting to contact one of the external data sources (countries or exchange rates).
type ExternalAPIError struct {
	// Source indicates which external API failed (e.g., "Countries API" or "Exchange Rate API").
	Source string
	// Err holds the original underlying error for logging/debugging.
	Err error
}

// Error implements the standard Go error interface.
func (e *ExternalAPIError) Error() string {
	return fmt.Sprintf("failed to fetch data from %s: %v", e.Source, e.Err)
}

// NewExternalAPIError is a helper function to create the custom error.
func NewExternalAPIError(source string, err error) *ExternalAPIError {
	return &ExternalAPIError{
		Source: source,
		Err:    err,
	}
}
