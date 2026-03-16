package exceptions

func NewClientError(err string) ExceptionError {
	return &exceptionError{
		message:    err,
		statusCode: 400,
	}
}
