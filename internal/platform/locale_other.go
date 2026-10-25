//go:build !windows && !darwin

package platform

import "os"

func SystemLocale() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale := os.Getenv(key); locale != "" {
			return locale
		}
	}
	return ""
}
