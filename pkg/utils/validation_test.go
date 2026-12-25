package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type passwordValidationRequest struct {
	Password string `validate:"required,min=8,maxBytes=72,containsUppercaseLetter,containsLowercaseLetter,containsNumber,containsSpecialCharacter"`
}

func TestValidateStructPasswordMaxBytes(t *testing.T) {
	valid := "Aa1!" + strings.Repeat("a", 68)
	require.NoError(t, ValidateStruct(passwordValidationRequest{Password: valid}))

	tooLong := "Aa1!" + strings.Repeat("a", 69)
	require.Error(t, ValidateStruct(passwordValidationRequest{Password: tooLong}))

	multibyte := "Aa1!" + strings.Repeat("é", 35)
	require.Error(t, ValidateStruct(passwordValidationRequest{Password: multibyte}))
}
