package exceptions

import "strings"

func NewNotFound(err ...string) ExceptionError {
	message := "Data not found"
	if len(err) > 0 {
		message = strings.Join(err, "; ")
	}
	return &exceptionError{
		message:    message,
		statusCode: 404,
	}
}

// NewNotFoundError — alias untuk konsistensi dengan resume (msg tunggal)
func NewNotFoundError(msg string) ExceptionError {
	return &exceptionError{message: msg, statusCode: 404}
}
