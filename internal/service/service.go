package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorseCode(s string) bool {
	if s == "" {
		return false
	}
	// Азбука Морзе содержит только точки, тире, пробелы
	allowedChars := ".- "

	for _, char := range s {
		if !strings.ContainsRune(allowedChars, char) {
			return false
		}
	}
	return true
}

func Convert(s string) string {
	if isMorseCode(s) {
		return morse.ToText(s)
	} else {
		return morse.ToMorse(s)
	}

}
