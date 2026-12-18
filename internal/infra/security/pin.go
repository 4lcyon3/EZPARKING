// Package security agrupa utilidades criptográficas de la aplicación.
package security

import (
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type PINHasher struct{}

// Hash nunca guarda el PIN en claro: bcrypt con coste por defecto y sal aleatoria.
func (PINHasher) Hash(pin string) (string, error) {
	n := utf8.RuneCountInString(pin)
	if n < 4 || n > 12 {
		return "", errors.New("el PIN debe tener entre 4 y 12 caracteres")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (PINHasher) Verify(hash, pin string) bool {
	if hash == "" || pin == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil
}
