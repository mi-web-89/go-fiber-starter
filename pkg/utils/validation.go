package utils

import (
	"errors"
	"go-fiber-starter/pkg/constant"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		for _, tag := range []string{"json", "form"} {
			name := strings.Split(fld.Tag.Get(tag), ",")[0]
			if name != "" && name != "-" {
				return name
			}
		}

		return fld.Name
	})

	validate.RegisterValidation("containsNumber", func(fl validator.FieldLevel) bool {
		match, _ := regexp.MatchString(`[0-9]`, fl.Field().String())
		return match
	})

	validate.RegisterValidation("containsUppercaseLetter", func(fl validator.FieldLevel) bool {
		match, _ := regexp.MatchString(`[A-Z]`, fl.Field().String())
		return match
	})

	validate.RegisterValidation("containsLowercaseLetter", func(fl validator.FieldLevel) bool {
		match, _ := regexp.MatchString(`[a-z]`, fl.Field().String())
		return match
	})

	validate.RegisterValidation("containsSpecialCharacter", func(fl validator.FieldLevel) bool {
		match, _ := regexp.MatchString(`[!@#$%^&*()]`, fl.Field().String())
		return match
	})

	validate.RegisterValidation("validCourier", func(fl validator.FieldLevel) bool {
		_, ok := constant.COURIERS[fl.Field().String()]
		return ok
	})

	validate.RegisterValidation("maxBytes", func(fl validator.FieldLevel) bool {
		maxLen, err := strconv.Atoi(fl.Param())
		if err != nil {
			return false
		}
		return len(fl.Field().String()) <= maxLen
	})
}

func ValidateFile(ext string) bool {
	return constant.ALLOWED_EXTENSIONS[ext]
}

func ValidateStruct(s interface{}) error {
	if err := validate.Struct(s); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			messages := make([]string, 0, len(validationErrors))
			for _, fieldErr := range validationErrors {
				messages = append(messages, getValidationErrorMessage(fieldErr))
			}

			return errors.New(strings.Join(messages, ","))
		}

		return err
	}

	return nil
}

func getValidationErrorMessage(err validator.FieldError) string {
	fieldName := err.Field()

	switch err.Tag() {
	case "required":
		return fieldName + " is required"
	case "email":
		return "the email is invalid"
	case "min":
		return "the minimum length of " + fieldName + " is equals " + err.Param()
	case "max":
		return "the maximum length of " + fieldName + " is equals " + err.Param()
	case "maxBytes":
		return "the maximum length of " + fieldName + " is " + err.Param() + " bytes"
	case "containsNumber":
		return "the " + fieldName + " must contains number"
	case "containsUppercaseLetter":
		return "the " + fieldName + " must contains uppercase letter"
	case "containsLowercaseLetter":
		return "the " + fieldName + " must contains lowercase letter"
	case "containsSpecialCharacter":
		return "the " + fieldName + " must contains special character"
	case "validCourier":
		return "invalid courier"
	case "gte":
		return "the " + fieldName + " must be greater than or equal to 1"
	default:
		return "validation error in " + fieldName
	}
}
