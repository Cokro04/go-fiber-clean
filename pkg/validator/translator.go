package validator

import (
	"strings"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type TagTranslator interface {
	Tag() string
	Register(ut ut.Translator) error
	Translation(ut ut.Translator, fe validator.FieldError) string
}

type tagTranslatorImpl struct {
	TagName       string
	MessageFormat string
}

// Tag implements TagTranslator.
func (t tagTranslatorImpl) Tag() string {
	return t.TagName
}

// Register implements TagTranslator.
func (t tagTranslatorImpl) Register(ut ut.Translator) error {
	return ut.Add(t.TagName, t.MessageFormat, true)
}

// Translation implements TagTranslator.
func (t tagTranslatorImpl) Translation(ut ut.Translator, fe validator.FieldError) string {
	var acceptedValue string
	if value, ok := fe.Value().(AcceptedValuer); ok {
		acceptedValue = strings.Join(value.AcceptedValue(), ", ")
	}
	tn, _ := ut.T(t.TagName, fe.Field(), acceptedValue)
	return tn
}

func withCustomTranslator(tagName, messageFormat string) TagTranslator {
	return tagTranslatorImpl{
		TagName:       tagName,
		MessageFormat: messageFormat,
	}
}
