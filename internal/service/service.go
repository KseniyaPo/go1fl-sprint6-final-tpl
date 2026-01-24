package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Transform(str string) string {
	if len(strings.NewReplacer(".", "", "-", "", " ", "").Replace(str)) == 0 {

		return morse.ToText(str)
	}

	return morse.ToMorse(str)
}
