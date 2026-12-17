package linode

import (
	"errors"
	"net/url"
	"strconv"
)

type Page[T any] struct {
	Data    []T `json:"data"`
	Page    int `json:"page"`
	Pages   int `json:"pages"`
	Results int `json:"results"`
}

type ListOptions struct {
	Page     int
	PageSize int
	Filter   map[string]any
}

func (o ListOptions) query() (url.Values, error) {
	if o.Page < 0 {
		return nil, errors.New("page cannot be negative")
	}
	if o.PageSize < 0 || (o.PageSize > 0 && (o.PageSize < 25 || o.PageSize > 500)) {
		return nil, errors.New("page size must be between 25 and 500")
	}

	page := o.Page
	if page == 0 {
		page = 1
	}
	pageSize := o.PageSize
	if pageSize == 0 {
		pageSize = 100
	}

	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("page_size", strconv.Itoa(pageSize))
	return query, nil
}
