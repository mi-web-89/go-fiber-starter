package utils

import (
	"math"
	"strings"

	"gorm.io/gorm"
)

const (
	defaultLimit = 10
	defaultSort  = "id asc"
)

type Pagination struct {
	Limit                int             `json:"limit,omitempty" query:"limit"`
	Page                 int             `json:"page,omitempty" query:"page"`
	Sort                 string          `json:"sort,omitempty" query:"sort"`
	Search               string          `json:"search,omitempty" query:"search"`
	TotalRows            int64           `json:"total_rows"`
	TotalPages           int             `json:"total_pages"`
	Keyword              string          `json:"keyword"`
	Rows                 any             `json:"rows"`
	AllowedSearchColumns map[string]bool `json:"-" query:"-"`
	AllowedSortColumns   map[string]bool `json:"-" query:"-"`
}

func (p *Pagination) GetOffset() int {
	return (p.GetPage() - 1) * p.GetLimit()
}

func (p *Pagination) GetLimit() int {
	if p.Limit <= 0 {
		p.Limit = defaultLimit
	}
	return p.Limit
}

func (p *Pagination) GetPage() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	return p.Page
}

func (p *Pagination) GetSort() string {
	parts := strings.Fields(strings.TrimSpace(p.Sort))
	if len(parts) == 0 || len(parts) > 2 {
		return defaultSort
	}

	column := parts[0]
	direction := "asc"

	if len(parts) == 2 {
		direction = strings.ToLower(parts[1])
	}

	if direction != "asc" && direction != "desc" {
		return defaultSort
	}

	if !p.isAllowedColumn(column, p.AllowedSortColumns) {
		return defaultSort
	}

	return column + " " + direction
}

func (p *Pagination) GetSearch() string {
	return p.Search
}

func (p *Pagination) searchColumn() string {
	column := strings.TrimSpace(p.Keyword)
	if column == "" || !p.isAllowedColumn(column, p.AllowedSearchColumns) {
		return ""
	}
	return column
}

func (p *Pagination) isAllowedColumn(column string, allowed map[string]bool) bool {
	if allowed != nil {
		return allowed[column]
	}
	return column == "id"
}

func Paginate(value any, pagination *Pagination, db *gorm.DB) func(db *gorm.DB) *gorm.DB {
	var totalRows int64
	db.Model(value).Count(&totalRows)

	pagination.TotalRows = totalRows
	totalPages := int(math.Ceil(float64(totalRows) / float64(pagination.GetLimit())))
	pagination.TotalPages = totalPages

	return func(db *gorm.DB) *gorm.DB {
		query := db.Offset(pagination.GetOffset()).
			Limit(pagination.GetLimit()).
			Order(pagination.GetSort())

		if column := pagination.searchColumn(); column != "" && pagination.GetSearch() != "" {
			query = query.Where(column+" LIKE ?", pagination.GetSearch()+"%")
		}

		return query
	}
}
