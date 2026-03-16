package exceptions

func NewConflictError(message string) ExceptionError {
	return &exceptionError{
		message:    message,
		statusCode: 409,
	}
}
