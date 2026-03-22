package model

import "time"

// PageFilter 提供列表分页参数。
type PageFilter struct {
	Page     int
	PageSize int
}

// Limit 返回分页大小。
func (f PageFilter) Limit() int {
	if f.PageSize <= 0 {
		return 20
	}
	if f.PageSize > 100 {
		return 100
	}
	return f.PageSize
}

// Offset 返回分页偏移。
func (f PageFilter) Offset() int {
	page := f.Page
	if page <= 0 {
		page = 1
	}
	return (page - 1) * f.Limit()
}

// Normalize 返回归一化后的分页参数。
func (f PageFilter) Normalize() PageFilter {
	f.PageSize = f.Limit()
	if f.Page <= 0 {
		f.Page = 1
	}
	return f
}

// UserListFilter 表示用户列表过滤条件。
type UserListFilter struct {
	PageFilter
	Status      *int8
	IsSuperuser *bool
	Keyword     string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

// RoleListFilter 表示角色列表过滤条件。
type RoleListFilter struct {
	PageFilter
	Status      *int8
	Keyword     string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

// MenuListFilter 表示菜单列表过滤条件。
type MenuListFilter struct {
	PageFilter
	Status      *int8
	Type        *int8
	ParentID    *uint64
	Category    string
	Keyword     string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}
