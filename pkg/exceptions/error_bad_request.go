package exceptions

func NewBadRequestError(message string) ExceptionError {
	return &exceptionError{
		message:    message,
		statusCode: 400,
	}
}
