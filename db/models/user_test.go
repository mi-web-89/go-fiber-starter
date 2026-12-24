package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRoleScan(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		want    Role
		wantErr bool
	}{
		{name: "bytes", value: []byte("admin"), want: Admin},
		{name: "string", value: "user", want: Enduser},
		{name: "nil", value: nil, want: ""},
		{name: "invalid type", value: 123, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var role Role
			err := role.Scan(tt.value)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, role)
		})
	}
}
