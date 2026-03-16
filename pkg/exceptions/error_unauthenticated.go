package exceptions

var ErrUnauthenticated = &exceptionError{
	message:    "Unauthenticated",
	statusCode: 401,
}

func NewUnauthenticatedError(message string) error {
	return &exceptionError{
		message:    message,
		statusCode: 401,
	}
}
