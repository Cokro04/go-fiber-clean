package exceptions

func NewForbiddenError(message string) ExceptionError {
	return &exceptionError{
		message:    message,
		statusCode: 403,
	}
}
