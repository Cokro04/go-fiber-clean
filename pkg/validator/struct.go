package validator

type ValidationError struct {
	Message string            `json:"message"`
	Field   []ValidationField `json:"field"`
}
type ValidationField struct {
	Tag       string `json:"tag"`
	Parameter string `json:"parameter"`
	Message   string `json:"message"`
}

func (v ValidationError) Error() string {
	return v.Message
}
