package auth

import (
	"strings"
	"testing"

	"go-fiber-starter/pkg/utils"

	"github.com/stretchr/testify/require"
)

func TestLoginRequestPasswordMaxBytes(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "72 bytes allowed",
			password: "Aa1!" + strings.Repeat("a", 68),
		},
		{
			name:     "73 bytes rejected",
			password: "Aa1!" + strings.Repeat("a", 69),
			wantErr:  true,
		},
		{
			name:     "multibyte over 72 bytes rejected",
			password: "Aa1!" + strings.Repeat("é", 35),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &LoginRequest{
				Email:    "test@example.com",
				Password: tt.password,
			}

			err := utils.ValidateStruct(req)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
