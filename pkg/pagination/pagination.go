package pagination

import (
	"math"
)

// Params represents pagination parameters
type Params struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Page   int `json:"page"`
}

// Meta represents pagination metadata
type Meta struct {
	Total       int `json:"total"`
	Limit       int `json:"limit"`
	Offset      int `json:"offset"`
	Page        int `json:"page"`
	TotalPages  int `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}

// NewParams creates pagination parameters from limit and offset
func NewParams(limit, offset int) *Params {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	page := (offset / limit) + 1

	return &Params{
		Limit:  limit,
		Offset: offset,
		Page:   page,
	}
}

// NewParamsFromPage creates pagination parameters from page and limit
func NewParamsFromPage(page, limit int) *Params {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	return &Params{
		Limit:  limit,
		Offset: offset,
		Page:   page,
	}
}

// NewMeta creates pagination metadata
func NewMeta(total int, params *Params) *Meta {
	totalPages := int(math.Ceil(float64(total) / float64(params.Limit)))
	hasNext := params.Page < totalPages
	hasPrevious := params.Page > 1

	return &Meta{
		Total:       total,
		Limit:       params.Limit,
		Offset:      params.Offset,
		Page:        params.Page,
		TotalPages:  totalPages,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}
}
