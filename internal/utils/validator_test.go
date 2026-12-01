package utils

import (
	"testing"
)

func TestValidateEmail(t *testing.T) {
	testCases := []struct {
		email      string
		shouldPass bool
	}{
		{"test@example.com", true},
		{"invalid.email", false},
		{"test.name@example.com", true},
	}

	for _, tc := range testCases {
		result := ValidateEmail(tc.email)
		if result != tc.shouldPass {
			t.Errorf("For email %s, expected pass: %v, but got: %v", tc.email, tc.shouldPass, result)
		}
	}
}

func TestValidateURL(t *testing.T) {
	testCases := []struct {
		url        string
		shouldPass bool
	}{
		{"https://example.com", true},
		{"invalid.url", false},
		{"http://example.com/path?param=value", true},
		{"ftp://example.com", false},
		{"http://", false},
		{"https://", false},
	}

	for _, tc := range testCases {
		result := ValidateURL(tc.url)
		if result != tc.shouldPass {
			t.Errorf("For URL %s, expected pass: %v, but got: %v", tc.url, tc.shouldPass, result)
		}
	}
}

func TestNormalizeURL(t *testing.T) {
	testCases := []struct {
		in     string
		out    string
		ok     bool
	}{
		{"", "", true},
		{"  ", "", true},
		{"https://example.com", "https://example.com", true},
		{"example.com", "https://example.com", true},
		{"www.example.com/path", "https://www.example.com/path", true},
		{"ftp://example.com", "ftp://example.com", false},
		{"javascript:alert(1)", "https://javascript:alert(1)", false},
		{"http://", "http://", false},
	}

	for _, tc := range testCases {
		out, ok := NormalizeURL(tc.in)
		if ok != tc.ok || out != tc.out {
			t.Errorf("NormalizeURL(%q) = (%q, %v), want (%q, %v)", tc.in, out, ok, tc.out, tc.ok)
		}
	}
}
