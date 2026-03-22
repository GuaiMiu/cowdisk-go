package dto

// CreateRoleRequest 表示后台创建角色请求。
type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=64"`
	Status      int8     `json:"status"`
	Description string   `json:"description" binding:"max=255"`
	MenuIDs     []uint64 `json:"menu_ids"`
}

// UpdateRoleRequest 表示后台更新角色请求。
type UpdateRoleRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=64"`
	Status      int8     `json:"status"`
	Description string   `json:"description" binding:"max=255"`
	MenuIDs     []uint64 `json:"menu_ids"`
}

// RoleItem 表示后台角色列表和详情响应。
type RoleItem struct {
	ID             uint64   `json:"id"`
	Name           string   `json:"name"`
	PermissionChar string   `json:"permission_char"`
	Status         int8     `json:"status"`
	Description    string   `json:"description"`
	MenuIDs        []uint64 `json:"menu_ids"`
}

