package handler

import (
	"net/mail"
)

// validEmail reports whether email is a bare address like "a@example.com".
// It rejects the "Name <a@example.com>" form that mail.ParseAddress also accepts.
func validateEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err != nil && addr.Address == email
}
