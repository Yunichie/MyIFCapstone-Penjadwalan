package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// ValidateNewPassword returns nil when the password is acceptable, otherwise a
// validation detail keyed by the request field.
func ValidateNewPassword(password, old, initial string) map[string]string {
	var msg string
	switch {
	case len(password) < 8:
		msg = "minimal 8 karakter"
	case len(password) > 72:
		msg = "maksimal 72 byte"
	case password == old || password == initial:
		msg = "tidak boleh sama dengan kata sandi lama atau kata sandi awal"
	default:
		return nil
	}
	return map[string]string{"kata_sandi_baru": msg}
}
