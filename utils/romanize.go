// utils/romanize_name.go
package utils

import (
	"strings"
	"sync"
)

var (
	once      sync.Once
	romanizer RomanizeService
)

// init (once) with sane defaults; zero external wiring in HTTP layer.
func initRomanizer() {
	romanizer = NewRomanizeService(Options{
		ChineseUseToneMarks:  false,
		JapaneseUseKagome:    true,
		JapaneseRomaji:       HepBurn,
		CyrillicSchema:       Wikipedia,
		UseEKTranslit:        false,
		EnableICU:            false,
		WrapOriginalInParens: true, // critical: yields "Romanized (原文)"
	})
}

// RomanizeDisplayName returns a formatted suffix to append to the original name,
// e.g. " (Zhang Wei)" if the input is non-Latin. For Latin inputs, returns "".
// It NEVER returns the original input to avoid "Name (Name)" double-ups.
func RomanizeDisplayName(name string) string {
	n := strings.TrimSpace(name)
	if n == "" {
		return ""
	}
	once.Do(initRomanizer)
	if romanizer == nil {
		return ""
	}
	// Service.DisplayName should already:
	// - return "" for Latin/ASCII names,
	// - return "(<romanized>)" or "<romanized>" depending on opts.
	d := strings.TrimSpace(romanizer.DisplayName(n))
	return d // empty for already-Latin, formatted for non-Latin
}

// AppendRomanizedOnceWithLimit appends the formatted romanized suffix exactly once,
// but only if the final UTF-8 byte length would be <= maxBytes.
// Returns the original string unchanged if already Latin, already appended,
// or if appending would exceed the limit.
func AppendRomanizedOnceWithLimit(s string, maxBytes int) string {
	base := strings.TrimSpace(s)
	if base == "" {
		return ""
	}

	suffix := strings.TrimSpace(RomanizeDisplayName(base)) // "" for Latin; "(Zhang Wei)" or "Zhang Wei" for non-Latin
	if suffix == "" {
		return base
	}

	// Idempotence guard (avoid double-append)
	if strings.HasSuffix(base, suffix) || strings.Contains(base, " "+suffix) {
		return base
	}

	sep := WhiteSpace // or constants.Whitespace
	// Check UTF-8 byte length BEFORE appending
	if len(base)+len(sep)+len(suffix) > maxBytes {
		return base // do not append if it would exceed the limit
	}

	return base + sep + suffix
}

// AppendRomanizedOnce Convenience wrapper for the required 90-byte limit.
func AppendRomanizedOnce(s string) string {
	// Yanolja limit of 30 Korean Characters (120 UTF-8 bytes)
	return AppendRomanizedOnceWithLimit(s, 120)
}
