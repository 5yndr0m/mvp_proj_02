package utils

import "os"

// AcademyName returns the academy name from the ACADEMY_NAME environment variable.
// Defaults to "Example Academy" if not set.
func AcademyName() string {
	if name := os.Getenv("ACADEMY_NAME"); name != "" {
		return name
	}
	return "Example Academy"
}
