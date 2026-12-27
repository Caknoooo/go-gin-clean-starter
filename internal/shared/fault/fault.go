package fault

import "errors"

type Error struct {
	message string
}

func New(message string) error {
	return &Error{message: message}
}

func (e *Error) Error() string {
	return e.message
}

func Message(err error) (string, bool) {
	var known *Error
	if errors.As(err, &known) {
		return known.message, true
	}
	return "", false
}
