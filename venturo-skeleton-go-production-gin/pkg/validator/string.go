package validator

import (
	"regexp"
	"strings"

	ut "github.com/go-playground/universal-translator"
	v10 "github.com/go-playground/validator/v10"
)

// RegisterStringValidation register string validation
// Reference:
// - https://pkg.go.dev/github.com/go-playground/validator/v10#section-readme
func RegisterStringValidation(validate *v10.Validate, trans ut.Translator) {
	// Code validation
	validate.RegisterValidation("code", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[a-zA-Z0-9\-_]*$`).MatchString(str)
	})
	validate.RegisterTranslation("code", trans, func(ut ut.Translator) error {
		return ut.Add("code", "{0} can only contain letters, numbers, hyphens (-) and underscores (_)", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("code", fe.Field())
		return t
	})

	// Username validation
	validate.RegisterValidation("username", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[a-zA-Z0-9\._]+$`).MatchString(str)
	})
	validate.RegisterTranslation("username", trans, func(ut ut.Translator) error {
		return ut.Add("username", "{0} can only contain letters, numbers, dots (.) and underscores (_)", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("username", fe.Field())
		return t
	})

	// Date format validation
	validate.RegisterValidation("date", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^(\d{4})-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`).MatchString(str)
	})
	validate.RegisterTranslation("date", trans, func(ut ut.Translator) error {
		return ut.Add("date", "{0} must be a date with format YYYY-MM-DD", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("date", fe.Field())
		return t
	})

	// Date format validation
	validate.RegisterValidation("date_time", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^(\d{4})-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])\s([01]\d|2[0-3]):([0-5]\d):([0-5]\d)$`).MatchString(str)
	})
	validate.RegisterTranslation("date_time", trans, func(ut ut.Translator) error {
		return ut.Add("date_time", "{0} must be a date with format YYYY-MM-DD HH:mm:ss", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("date_time", fe.Field())
		return t
	})

	// Name validation
	validate.RegisterValidation("name", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[a-zA-Z0-9\s\-]*$`).MatchString(str)
	})
	validate.RegisterTranslation("name", trans, func(ut ut.Translator) error {
		return ut.Add("name", "{0} can only contain letters, numbers, spaces and hyphens (-)", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("name", fe.Field())
		return t
	})

	// Description validation
	validate.RegisterValidation("description", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[a-zA-Z0-9\s'\-,\.&/]+$`).MatchString(str)
	})
	validate.RegisterTranslation("description", trans, func(ut ut.Translator) error {
		return ut.Add("description", "{0} hanya boleh berisi huruf, angka, spasi, apostrof ('), tanda hubung (-), koma (,), titik (.), ampersand (&) dan garis miring (/)", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("description", fe.Field())
		return t
	})

	// Address validation
	validate.RegisterValidation("address", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[a-zA-Z0-9\s\-'.,/()]+$`).MatchString(str)
	})
	validate.RegisterTranslation("address", trans, func(ut ut.Translator) error {
		return ut.Add("address", "{0} hanya boleh berisi huruf, angka, spasi, tanda hubung (-), apostrof ('), koma (,), titik (.), garis miring (/) dan tanda kurung ()", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("address", fe.Field())
		return t
	})

	// Trim validation
	validate.RegisterValidation("trim", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return str == strings.TrimSpace(str)
	})
	validate.RegisterTranslation("trim", trans, func(ut ut.Translator) error {
		return ut.Add("trim", "{0} cannot have spaces at the beginning or end", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("trim", fe.Field())
		return t
	})

	// Phone validation
	validate.RegisterValidation("phone", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^62[0-9]{9,12}$`).MatchString(str)
	})
	validate.RegisterTranslation("phone", trans, func(ut ut.Translator) error {
		return ut.Add("phone", "{0} must be a valid phone number starting with 62 and 10-13 digits long", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("phone", fe.Field())
		return t
	})

	// Account number validation
	validate.RegisterValidation("account_number", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()
		return regexp.MustCompile(`^[0-9]{5,16}$`).MatchString(str)
	})
	validate.RegisterTranslation("account_number", trans, func(ut ut.Translator) error {
		return ut.Add("account_number", "{0} harus berupa nomor rekening bank dengan panjang 5-16 digit", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("account_number", fe.Field())
		return t
	})

	// Include validation (multiple values separated by comma)
	validate.RegisterValidation("includes", func(fl v10.FieldLevel) bool {
		param := fl.Param()
		if param == "" {
			return false
		}

		allowedValues := strings.Split(param, " ")
		fieldValue := fl.Field().String()

		// Handle empty field value
		if fieldValue == "" {
			return false
		}

		inputValues := strings.Split(fieldValue, ",")

		// Check if all input values are in the allowed values
		for _, inputVal := range inputValues {
			inputVal = strings.TrimSpace(inputVal)

			// Skip empty values after trimming
			if inputVal == "" {
				continue
			}

			found := false
			for _, allowedVal := range allowedValues {
				allowedVal = strings.TrimSpace(allowedVal)
				if inputVal == allowedVal {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	})

	validate.RegisterTranslation("includes", trans, func(ut ut.Translator) error {
		return ut.Add("includes", "{0} must contain comma-separated values from [{1}]", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("includes", fe.Field(), fe.Param())
		return t
	})

	// Numbers validation (single number or comma-separated list of numbers)
	validate.RegisterValidation("numbers", func(fl v10.FieldLevel) bool {
		str := fl.Field().String()

		// Handle empty field value
		if str == "" {
			return false
		}

		// Split by comma and validate each part
		numbers := strings.Split(str, ",")

		for _, num := range numbers {
			num = strings.TrimSpace(num)

			// Skip empty values after trimming
			if num == "" {
				return false
			}

			// Check if it's a valid number (digits only)
			if !regexp.MustCompile(`^[0-9]+$`).MatchString(num) {
				return false
			}
		}

		return true
	})
	validate.RegisterTranslation("numbers", trans, func(ut ut.Translator) error {
		return ut.Add("numbers", "{0} must be a number or comma-separated list of numbers (example: 1,2,3 or 100)", true)
	}, func(ut ut.Translator, fe v10.FieldError) string {
		t, _ := ut.T("numbers", fe.Field())
		return t
	})
}

// ConvertSnakeCase converts the field name to snake case
func ConvertSnakeCase(fieldName string) string {
	var re = regexp.MustCompile("([a-z0-9])([A-Z])")
	snake := re.ReplaceAllString(fieldName, "${1}_${2}")
	return strings.ToLower(snake)
}

func StructNamespace(namespace string) string {
	// Split the namespace
	parts := strings.Split(namespace, ".")

	// Remove the struct name (first element)
	parts = parts[1:]

	// Join the parts
	return ConvertSnakeCase(strings.Join(parts, "."))
}
