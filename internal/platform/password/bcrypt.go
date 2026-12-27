package password

import (
	"errors"

	"github.com/Caknoooo/go-gin-clean-starter/internal/shared/fault"
	"golang.org/x/crypto/bcrypt"
)

var errTooLong = fault.New("password length exceeds 72 bytes")

type Bcrypt struct{}

func (Bcrypt) Hash(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", errTooLong
	}
	return string(hash), err
}

func (Bcrypt) Matches(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
