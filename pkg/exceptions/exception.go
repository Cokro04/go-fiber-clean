package exceptions

type ExceptionError interface {
	Error() string
	StatusCode() int
}

type exceptionError struct {
	message    string
	statusCode int
}

func (e *exceptionError) Error() string {
	return e.message
}

func (e *exceptionError) StatusCode() int {
	return e.statusCode
}
