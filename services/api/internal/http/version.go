package version

import "os"

func Value() string {
	// overridden by CI/build args
	if v := os.Getenv("APP_VERSION"); v != "" {
		return v
	}
	return "dev"
}
