package exceptions

func NewUnprocessableError(message string) ExceptionError {
	return &exceptionError{
		message:    message,
		statusCode: 422,
	}
}
