package pagination

import "strings"

type OrderBy struct {
	Field string
	Desc  bool
}

type ListOption func(*ListOptions)
type ListOptions struct {
	Page     int
	PageSize int
	OrderBy  []OrderBy
}

func DefaultListOptions() *ListOptions { return &ListOptions{} }
func ApplyListOptions(opts ...ListOption) *ListOptions {
	o := DefaultListOptions()
	for _, opt := range opts {
		opt(o)
	}
	return o
}
func WithPage(page int) ListOption             { return func(o *ListOptions) { o.Page = page } }
func WithPageSize(size int) ListOption         { return func(o *ListOptions) { o.PageSize = size } }
func WithOrderBy(orderBy []OrderBy) ListOption { return func(o *ListOptions) { o.OrderBy = orderBy } }
func FormatOrderBy(orderBy []OrderBy) string {
	parts := make([]string, 0, len(orderBy))
	for _, ob := range orderBy {
		direction := " asc"
		if ob.Desc {
			direction = " desc"
		}
		parts = append(parts, ob.Field+direction)
	}
	return strings.Join(parts, ", ")
}
func ParseOrderBy(value string) []OrderBy {
	var result []OrderBy
	for _, part := range strings.Split(value, ",") {
		fields := strings.Fields(strings.TrimSpace(part))
		if len(fields) == 0 {
			continue
		}
		result = append(result, OrderBy{Field: fields[0], Desc: len(fields) > 1 && strings.EqualFold(fields[1], "desc")})
	}
	return result
}
