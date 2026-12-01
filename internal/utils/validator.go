package utils

import (
	"net/url"
	"strings"

	"github.com/asaskevich/govalidator"
)

func ValidateEmail(email string) bool {
	return govalidator.IsEmail(email)
}

func ValidateURL(v string) bool {
	u, err := url.ParseRequestURI(v)
	if err != nil {
		return false
	}
	if len(u.Scheme) == 0 {
		return false
	}
	// Must https or http
	if u.Scheme != "https" && u.Scheme != "http" {
		return false
	}
	// Reject scheme-only values like "http://" (ParseRequestURI accepts them).
	if u.Host == "" {
		return false
	}
	return true
}

// NormalizeURL trims and, when needed, prefixes https:// for bare hosts
// (same UX as the frontend HeaderLink). Empty input is valid. Values that
// already include a scheme (://) are left unchanged and must validate as-is.
func NormalizeURL(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", true
	}
	if ValidateURL(v) {
		return v, true
	}
	if !strings.Contains(v, "://") {
		v = "https://" + v
	}
	if ValidateURL(v) {
		return v, true
	}
	return v, false
}
