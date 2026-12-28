package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetConfigList(t *testing.T) {
	t.Setenv("APP_MODE", "production")

	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{
			name:  "comma separated with spaces",
			value: "http://localhost:3000, https://example.com",
			want:  []string{"http://localhost:3000", "https://example.com"},
		},
		{
			name:  "drops empty entries",
			value: " a, , b ,, c ",
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "single value",
			value: "http://localhost:3000",
			want:  []string{"http://localhost:3000"},
		},
		{
			name:  "empty value",
			value: "",
			want:  []string{},
		},
		{
			name:  "only commas and whitespace",
			value: " , , ",
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_LIST", tt.value)
			require.Equal(t, tt.want, GetConfigList("TEST_LIST"))
		})
	}
}
