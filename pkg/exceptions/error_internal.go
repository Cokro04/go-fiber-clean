package exceptions

func NewInternalError(message string) ExceptionError {
	return &exceptionError{
		message:    message,
		statusCode: 500,
	}
}
