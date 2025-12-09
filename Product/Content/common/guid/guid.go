package guid

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// The format is processing date (yyyy-MM-dd) + 32-bit Guid without delimiters
// Done as per trip suppliers document requirement

// generateGUID generates a new GUID and returns it as a string without delimiters
func generateGUID() (string, error) {
	guid, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed to generate GUID: %w", err)
	}
	return guid.String(), nil
}

// getFormattedDate returns the current date in yyyy-MM-dd format
func getFormattedDate() string {
	return time.Now().Format("2006-01-02")
}

// generateFormattedGUID generates a processing GUID in the format yyyy-MM-dd + 32-bit GUID without delimiters
func generateFormattedGUID() (string, error) {
	date := getFormattedDate()
	guid, err := generateGUID()
	if err != nil {
		return "", err
	}
	// Remove hyphens from GUID
	guid = guid[0:8] + guid[9:13] + guid[14:18] + guid[19:23] + guid[24:]
	return date + guid, nil
}
func GetSequenceID() (string, error) {
	formattedGUID, err := generateFormattedGUID()
	if err != nil {
		log.Fatalf("Error generating processing GUID: %v", err)
		return "", err
	}
	return formattedGUID, nil
}
