package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// TextRule names the rule a required one-line text breaks, or nothing.
// The database cannot store a NUL, and no name needs the other control characters.
func TextRule(value string, maxLength int) string {
	return TextRuleFunc(value, maxLength, unicode.IsControl)
}

// MultilineRule is TextRule for a text that may run over several lines.
func MultilineRule(value string, maxLength int) string {
	return TextRuleFunc(value, maxLength, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
	})
}

// TextRuleFunc is TextRule with its own set of characters that are refused.
func TextRuleFunc(value string, maxLength int, forbidden func(rune) bool) string {
	switch {
	case value == "":
		return "required"
	case utf8.RuneCountInString(value) > maxLength:
		return "maxLength"
	case strings.ContainsFunc(value, forbidden):
		return "invalidValue"
	}
	return ""
}
