package handlers

import (
	"sync"
)

// Validation errors storage
var (
	ValidationErrors = make(map[string][]string)
	ValidationMutex  sync.RWMutex
)

// SetValidationErrors stores validation errors for a session
func SetValidationErrors(sessionID string, errors []string) {
	ValidationMutex.Lock()
	defer ValidationMutex.Unlock()
	ValidationErrors[sessionID] = errors
}

// GetValidationErrors retrieves and clears validation errors for a session
func GetValidationErrors(sessionID string) []string {
	ValidationMutex.RLock()
	defer ValidationMutex.RUnlock()

	if errors, ok := ValidationErrors[sessionID]; ok {
		// Clear errors after retrieval
		go func() {
			ValidationMutex.Lock()
			delete(ValidationErrors, sessionID)
			ValidationMutex.Unlock()
		}()
		return errors
	}
	return nil
}

// ClearValidationErrors removes validation errors for a session
func ClearValidationErrors(sessionID string) {
	ValidationMutex.Lock()
	defer ValidationMutex.Unlock()
	delete(ValidationErrors, sessionID)
}

// HasValidationErrors checks if there are validation errors for a session
func HasValidationErrors(sessionID string) bool {
	ValidationMutex.RLock()
	defer ValidationMutex.RUnlock()
	_, exists := ValidationErrors[sessionID]
	return exists
}
