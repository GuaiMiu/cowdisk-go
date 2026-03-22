package dto

// CreateUserRequest 表示后台创建用户请求。
type CreateUserRequest struct {
	Username    string   `json:"username" binding:"required,min=3,max=64"`
	Email       string   `json:"email" binding:"required,email,max=128"`
	Password    string   `json:"password" binding:"required,min=6,max=72"`
	Nickname    string   `json:"nickname" binding:"max=64"`
	Status      int8     `json:"status"`
	IsSuperuser bool     `json:"is_superuser"`
	TotalSpace  int64    `json:"total_space"`
	RoleIDs     []uint64 `json:"role_ids"`
}

// UpdateUserRequest 表示后台更新用户请求。
type UpdateUserRequest struct {
	Username    string   `json:"username" binding:"required,min=3,max=64"`
	Email       string   `json:"email" binding:"required,email,max=128"`
	Password    string   `json:"password" binding:"omitempty,min=6,max=72"`
	Nickname    string   `json:"nickname" binding:"max=64"`
	Status      int8     `json:"status"`
	IsSuperuser bool     `json:"is_superuser"`
	TotalSpace  int64    `json:"total_space"`
	UsedSpace   int64    `json:"used_space"`
	AvatarPath  string   `json:"avatar_path" binding:"max=255"`
	RoleIDs     []uint64 `json:"role_ids"`
}

// UserItem 表示后台用户列表和详情响应。
type UserItem struct {
	ID          uint64   `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Nickname    string   `json:"nickname"`
	Status      int8     `json:"status"`
	IsSuperuser bool     `json:"is_superuser"`
	TotalSpace  int64    `json:"total_space"`
	UsedSpace   int64    `json:"used_space"`
	AvatarPath  string   `json:"avatar_path"`
	RoleIDs     []uint64 `json:"role_ids"`
}

// BatchDeleteRequest 表示后台批量删除请求。
type BatchDeleteRequest struct {
	IDs []uint64 `json:"ids" binding:"required,min=1,dive,gt=0"`
}

// UserListQuery 表示用户列表查询条件。
type UserListQuery struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
	Status      *int8  `form:"status"`
	IsSuperuser *bool  `form:"is_superuser"`
	Keyword     string `form:"keyword"`
	StartDate   string `form:"start_date"`
	EndDate     string `form:"end_date"`
}

// RoleListQuery 表示角色列表查询条件。
type RoleListQuery struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"page_size"`
	Status    *int8  `form:"status"`
	Keyword   string `form:"keyword"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// MenuListQuery 表示菜单列表查询条件。
type MenuListQuery struct {
	Page      int     `form:"page"`
	PageSize  int     `form:"page_size"`
	Status    *int8   `form:"status"`
	Type      *int8   `form:"type"`
	ParentID  *uint64 `form:"parent_id"`
	Category  string  `form:"category"`
	Keyword   string  `form:"keyword"`
	StartDate string  `form:"start_date"`
	EndDate   string  `form:"end_date"`
}

// BatchStatusRequest 表示批量启停请求。
type BatchStatusRequest struct {
	IDs    []uint64 `json:"ids" binding:"required,min=1,dive,gt=0"`
	Status int8     `json:"status" binding:"oneof=0 1"`
}
