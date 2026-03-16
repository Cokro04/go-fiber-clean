package validator

import (
	"go-fiber-clean/internal/types"
	"mime/multipart"
	"reflect"
	"strings"

	enl "github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

func NewValidator() Validator {
	validate := validator.New()
	// register custom field type
	validate.RegisterCustomTypeFunc(ValidateValuerValid, types.DateOnly{})
	validate.RegisterValidation("isvalid", ValidateValuerIsValid)

	// register custom file upload validator
	validate.RegisterValidation("file_required", ValidateFileRequired)

	en := enl.New()
	uni := ut.New(en, en)

	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)
	/* register translation */
	// isvalid
	isvalidTrans := withCustomTranslator("isvalid", "{0} must be a valid accepted value [{1}]")
	validate.RegisterTranslation(isvalidTrans.Tag(), trans, isvalidTrans.Register, isvalidTrans.Translation)

	// file_required
	fileRequiredTrans := withCustomTranslator("file_required", "{0} file is required")
	validate.RegisterTranslation(fileRequiredTrans.Tag(), trans, fileRequiredTrans.Register, fileRequiredTrans.Translation)

	return &validatorImpl{
		validate: validate,
		trans:    trans,
	}
}

type Validator interface {
	ValidateJson(payload any) error
}

type validatorImpl struct {
	validate *validator.Validate
	trans    ut.Translator
}

// ValidateJson implements Validator.
func (v *validatorImpl) ValidateJson(payload any) (err error) {
	// register function to get tag name from json tags.
	v.validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	validationError := ValidationError{}
	err = v.validate.Struct(payload)
	if err != nil {
		msgs := []string{}
		for _, errs := range err.(validator.ValidationErrors) {
			field := ValidationField{
				Tag:       errs.Tag(),
				Parameter: errs.Field(),
				Message:   errs.Translate(v.trans),
			}
			validationError.Field = append(validationError.Field, field)
			msgs = append(msgs, errs.Translate(v.trans))
		}
		validationError.Message = "Validation Error : " + strings.Join(msgs, "; ")
	}
	if len(validationError.Field) == 0 {
		return nil
	}
	return validationError
}
func ValidateValuerValid(field reflect.Value) interface{} {
	if valuer, ok := field.Interface().(Valuer); ok {
		val := valuer.IsValid()
		return val
	}
	return false
}
func ValidateValuerIsValid(fl validator.FieldLevel) bool {
	if valuer, ok := fl.Field().Interface().(Valuer); ok {
		return valuer.IsValid()
	}
	return false
}

// ValidateFileRequired validates that a file upload field is not nil and has content
func ValidateFileRequired(fl validator.FieldLevel) bool {
	// Try to get the field as *multipart.FileHeader
	file, ok := fl.Field().Interface().(*multipart.FileHeader)
	if !ok {
		// If not a file header, validation fails
		return false
	}

	// Check if file is not nil and has size > 0
	return file != nil && file.Size > 0
}
