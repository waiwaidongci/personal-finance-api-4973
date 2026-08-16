package model

func NormalizePagination(filter ListFilter) ListFilter {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	if filter.PageSize > 99 {
		filter.PageSize = 99
	}
	return filter
}
