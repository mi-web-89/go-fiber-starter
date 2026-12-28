package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func setValidConfigEnv(t *testing.T) {
	t.Setenv("APP_MODE", "production")
	t.Setenv("PORT", "8080")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USERNAME", "user")
	t.Setenv("DB_PASSWORD", "password")
	t.Setenv("DB_NAME", "app")
	t.Setenv("JWT_SECRET_KEY", "12345678901234567890123456789012")
	t.Setenv("JWT_EXPIRE_DURATION", "60")
	t.Setenv("CLOUDINARY_URL", "cloudinary://key:secret@cloud")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T)
		wantErr string
	}{
		{
			name:  "valid",
			setup: func(t *testing.T) {},
		},
		{
			name: "missing DB_NAME",
			setup: func(t *testing.T) {
				t.Setenv("DB_NAME", "")
			},
			wantErr: "DB_NAME is required",
		},
		{
			name: "short JWT secret",
			setup: func(t *testing.T) {
				t.Setenv("JWT_SECRET_KEY", "short")
			},
			wantErr: "JWT_SECRET_KEY must be at least 32 characters",
		},
		{
			name: "invalid PORT",
			setup: func(t *testing.T) {
				t.Setenv("PORT", "not-a-port")
			},
			wantErr: "PORT must be a valid port number",
		},
		{
			name: "invalid DB_PORT",
			setup: func(t *testing.T) {
				t.Setenv("DB_PORT", "70000")
			},
			wantErr: "DB_PORT must be a valid port number",
		},
		{
			name: "non-positive JWT expiration",
			setup: func(t *testing.T) {
				t.Setenv("JWT_EXPIRE_DURATION", "0")
			},
			wantErr: "JWT_EXPIRE_DURATION must be a positive integer",
		},
		{
			name: "CORS origins only whitespace",
			setup: func(t *testing.T) {
				t.Setenv("CORS_ALLOWED_ORIGINS", "   ")
			},
			wantErr: "CORS_ALLOWED_ORIGINS is required",
		},
		{
			name: "CORS origins only commas",
			setup: func(t *testing.T) {
				t.Setenv("CORS_ALLOWED_ORIGINS", " , , ")
			},
			wantErr: "CORS_ALLOWED_ORIGINS must contain at least one origin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidConfigEnv(t)
			tt.setup(t)

			err := validateConfig()

			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			require.Contains(t, err.Error(), tt.wantErr)
		})
	}
}
