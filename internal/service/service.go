package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Autoconvert(conv string) (string, error) {
	input := strings.TrimSpace(conv)

	if input == "" {
		return "", nil
	}

	// Проверяем, является ли строка кодом Морзе
	// Код Морзе содержит только точки, тире и пробелы
	isMorse := true
	for _, r := range input {
		if r != '.' && r != '-' && r != ' ' {
			isMorse = false
			break
		}
	}

	// Если это код Морзе - конвертируем в текст
	if isMorse {
		return morse.ToText(input), nil
	}

	// Иначе конвертируем текст в код Морзе
	return morse.ToMorse(input), nil
}
