package utils

import "os"

// AcademyName returns the academy name from the ACADEMY_NAME environment variable.
// Defaults to "International College of Business and Technology" if not set.
func AcademyName() string {
	if name := os.Getenv("ACADEMY_NAME"); name != "" {
		return name
	}
	return "International College of Business and Technology"
}
