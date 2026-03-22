package dto

// DeleteResult 表示删除操作结果。
type DeleteResult struct {
	Deleted bool `json:"deleted"`
}

// UserListResponseBody 表示用户列表统一响应。
type UserListResponseBody struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Data      UserListPage `json:"data"`
	Timestamp string       `json:"timestamp"`
}

// UserResponseBody 表示用户详情统一响应。
type UserResponseBody struct {
	Code      int      `json:"code"`
	Message   string   `json:"message"`
	Data      UserItem `json:"data"`
	Timestamp string   `json:"timestamp"`
}

// RoleListResponseBody 表示角色列表统一响应。
type RoleListResponseBody struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Data      RoleListPage `json:"data"`
	Timestamp string       `json:"timestamp"`
}

// RoleResponseBody 表示角色详情统一响应。
type RoleResponseBody struct {
	Code      int      `json:"code"`
	Message   string   `json:"message"`
	Data      RoleItem `json:"data"`
	Timestamp string   `json:"timestamp"`
}

// MenuListResponseBody 表示菜单列表统一响应。
type MenuListResponseBody struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Data      MenuListPage `json:"data"`
	Timestamp string       `json:"timestamp"`
}

// MenuResponseBody 表示菜单详情统一响应。
type MenuResponseBody struct {
	Code      int      `json:"code"`
	Message   string   `json:"message"`
	Data      MenuItem `json:"data"`
	Timestamp string   `json:"timestamp"`
}

// DeleteResponseBody 表示删除操作统一响应。
type DeleteResponseBody struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Data      DeleteResult `json:"data"`
	Timestamp string       `json:"timestamp"`
}

// BatchDeleteResult 表示批量删除结果。
type BatchDeleteResult struct {
	DeletedCount int `json:"deleted_count"`
}

// BatchDeleteResponseBody 表示批量删除统一响应。
type BatchDeleteResponseBody struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      BatchDeleteResult `json:"data"`
	Timestamp string            `json:"timestamp"`
}

// BatchStatusResult 表示批量状态更新结果。
type BatchStatusResult struct {
	UpdatedCount int `json:"updated_count"`
}

// BatchStatusResponseBody 表示批量状态更新统一响应。
type BatchStatusResponseBody struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      BatchStatusResult `json:"data"`
	Timestamp string            `json:"timestamp"`
}

// UserListPage 表示用户分页结果。
type UserListPage struct {
	List     []UserItem `json:"list"`
	Total    int64      `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

// RoleListPage 表示角色分页结果。
type RoleListPage struct {
	List     []RoleItem `json:"list"`
	Total    int64      `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

// MenuListPage 表示菜单分页结果。
type MenuListPage struct {
	List     []MenuItem `json:"list"`
	Total    int64      `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

