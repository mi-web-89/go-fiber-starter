package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaginationGetSort(t *testing.T) {
	tests := []struct {
		name    string
		sort    string
		allowed map[string]bool
		want    string
	}{
		{name: "empty defaults to id asc", sort: "", want: "id asc"},
		{name: "allowed column", sort: "username desc", allowed: map[string]bool{"username": true}, want: "username desc"},
		{name: "case-insensitive direction", sort: "username DESC", allowed: map[string]bool{"username": true}, want: "username desc"},
		{name: "disallowed column", sort: "email asc", allowed: map[string]bool{"username": true}, want: "id asc"},
		{name: "sql injection attempt", sort: "id; DROP TABLE users", allowed: map[string]bool{"id": true}, want: "id asc"},
		{name: "invalid direction", sort: "username sideways", allowed: map[string]bool{"username": true}, want: "id asc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Pagination{Sort: tt.sort, AllowedSortColumns: tt.allowed}
			require.Equal(t, tt.want, p.GetSort())
		})
	}
}

func TestPaginationSearchColumn(t *testing.T) {
	defaultPagination := Pagination{Keyword: "id"}
	require.Equal(t, "id", defaultPagination.searchColumn())

	disallowed := Pagination{Keyword: "email", AllowedSearchColumns: map[string]bool{"username": true}}
	require.Empty(t, disallowed.searchColumn())

	injection := Pagination{Keyword: "id; DROP TABLE users", AllowedSearchColumns: map[string]bool{"id": true}}
	require.Empty(t, injection.searchColumn())

	allowed := Pagination{Keyword: "username", AllowedSearchColumns: map[string]bool{"username": true}}
	require.Equal(t, "username", allowed.searchColumn())
}
