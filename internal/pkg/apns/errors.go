package apns

import "fmt"

type Error struct {
	StatusCode int
	Reason     string
	Body       string
}

func (e *Error) Error() string {
	return fmt.Sprintf("apns error %d: %s", e.StatusCode, e.Reason)
}

func IsUnregistered(err error) bool {
	apnsErr, ok := err.(*Error)
	return ok && apnsErr.StatusCode == 410
}
