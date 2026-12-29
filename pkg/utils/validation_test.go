package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type passwordValidationRequest struct {
	Password string `validate:"required,min=8,maxBytes=72,containsUppercaseLetter,containsLowercaseLetter,containsNumber,containsSpecialCharacter"`
}

type jsonFieldValidationRequest struct {
	ProvinceID uint `json:"province_id" validate:"required"`
}

type formFieldValidationRequest struct {
	Username string `form:"username" validate:"required"`
}

type courierValidationRequest struct {
	Courier string `json:"courier" validate:"validCourier"`
}

func TestValidateStructPasswordMaxBytes(t *testing.T) {
	valid := "Aa1!" + strings.Repeat("a", 68)
	require.NoError(t, ValidateStruct(passwordValidationRequest{Password: valid}))

	tooLong := "Aa1!" + strings.Repeat("a", 69)
	require.Error(t, ValidateStruct(passwordValidationRequest{Password: tooLong}))

	multibyte := "Aa1!" + strings.Repeat("é", 35)
	require.Error(t, ValidateStruct(passwordValidationRequest{Password: multibyte}))
}

func TestValidateStructUsesJSONFieldNames(t *testing.T) {
	err := ValidateStruct(jsonFieldValidationRequest{})
	require.EqualError(t, err, "province_id is required")
}

func TestValidateStructFallsBackToFormFieldNames(t *testing.T) {
	err := ValidateStruct(formFieldValidationRequest{})
	require.EqualError(t, err, "username is required")
}

func TestValidateStructValidCourier(t *testing.T) {
	require.NoError(t, ValidateStruct(courierValidationRequest{Courier: "jne"}))

	err := ValidateStruct(courierValidationRequest{Courier: "unknown"})
	require.EqualError(t, err, "invalid courier")
}

func TestGetValidationErrMessages(t *testing.T) {
	require.Equal(t, []string{}, GetValidationErrMessages(""))
	require.Equal(
		t,
		[]string{"username is required", "the email is invalid"},
		GetValidationErrMessages("username is required,the email is invalid,"),
	)
}
