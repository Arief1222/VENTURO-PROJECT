package validator

import (
	"errors"
	"strings"
	"sync"

	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	v10 "github.com/go-playground/validator/v10"
)

const InvalidPayload string = "One or more of the data you entered is invalid"

// Validator is the validator interface
type Validator interface {
	Validate(any) error
}

// StructNamespace returns the namespace of the struct
var (
	instance Validator
	once     sync.Once
)

// Get returns the validator instance
func Get() Validator {
	once.Do(func() {
		instance = InitValidator()
	})
	return instance
}

// validator is the validator struct
type validator struct {
	validator *v10.Validate
	trans     ut.Translator
}

// ValidationError is the validator error
type ValidationError struct {
	Message error
	Errors  map[string]string
}

// Error returns the error message
func (e *ValidationError) Error() string {
	return e.Message.Error()
}

// InitValidator creates a new validator
func InitValidator() Validator {
	validate := v10.New()
	language := id.New()
	uni := ut.New(en.New(), language)
	trans, _ := uni.GetTranslator(language.Locale())

	RegisterDefaultTranslations(validate, trans)
	RegisterStringValidation(validate, trans)

	return &validator{
		validator: validate,
		trans:     trans,
	}
}

// Validate validates the data
func (c *validator) Validate(data any) error {
	if err := c.validator.Struct(data); err != nil {
		validationErrs, ok := err.(v10.ValidationErrors)
		if !ok {
			return err // Return original error if type assertion fails
		}

		result := make(map[string]string)
		for _, e := range validationErrs {
			result[StructNamespace(e.Namespace())] = strings.Replace(e.Translate(c.trans), e.Field(), ConvertSnakeCase(e.Field()), -1)
		}

		// If no validation errors found, return nil
		if len(result) == 0 {
			return nil
		}

		message := InvalidPayload
		for _, v := range result {
			message = v
			break
		}

		return &ValidationError{
			Message: errors.New(message),
			Errors:  result,
		}
	}

	return nil
}

func NewValidationError(key string, value string) error {
	return &ValidationError{
		Message: errors.New(value),
		Errors:  map[string]string{key: value},
	}
}
