package response

import (
	"embed"
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v3"
)

//go:embed locales/*.json
var localeFiles embed.FS

const defaultLanguage = "th"

// messages holds the user-facing texts per language, keyed by error code or "rule.<name>".
var messages = map[string]map[string]string{
	"th": mustReadLocale("th"),
	"en": mustReadLocale("en"),
}

// Text returns the message of key in the language of the request.
func Text(c fiber.Ctx, key string) string {
	return messages[language(c.Get(fiber.HeaderAcceptLanguage))][key]
}

// Language is the supported language that an Accept-Language header asks for.
func Language(header string) string {
	return language(header)
}

// mustReadLocale panics on a broken file: it is embedded, so only a bad build can cause it.
func mustReadLocale(language string) map[string]string {
	raw, err := localeFiles.ReadFile("locales/" + language + ".json")
	if err != nil {
		panic(err)
	}
	var locale map[string]string
	if err := json.Unmarshal(raw, &locale); err != nil {
		panic(err)
	}
	return locale
}

// language picks the first supported language of an Accept-Language header.
func language(header string) string {
	for tag := range strings.SplitSeq(header, ",") {
		tag, _, _ = strings.Cut(tag, ";")
		primary, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
		primary = strings.ToLower(primary)
		if _, ok := messages[primary]; ok {
			return primary
		}
	}
	return defaultLanguage
}
