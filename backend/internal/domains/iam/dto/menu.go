package dto

// CreateMenuRequest 表示后台创建菜单请求。
type CreateMenuRequest struct {
	ParentID       uint64 `json:"parent_id"`
	Name           string `json:"name" binding:"required,max=128"`
	Type           int8   `json:"type" binding:"required,oneof=1 2 3"`
	RouteName      string `json:"route_name" binding:"max=128"`
	RouterPath     string `json:"router_path" binding:"max=255"`
	ComponentPath  string `json:"component_path" binding:"max=255"`
	Icon           string `json:"icon" binding:"max=64"`
	Redirect       string `json:"redirect" binding:"max=255"`
	PermissionChar string `json:"permission_char" binding:"max=128"`
	Category       string `json:"category" binding:"max=64"`
	Sort           int32  `json:"sort"`
	KeepAlive      bool   `json:"keep_alive"`
	Status         int8   `json:"status"`
	Description    string `json:"description" binding:"max=255"`
}

// UpdateMenuRequest 表示后台更新菜单请求。
type UpdateMenuRequest struct {
	ParentID       uint64 `json:"parent_id"`
	Name           string `json:"name" binding:"required,max=128"`
	Type           int8   `json:"type" binding:"required,oneof=1 2 3"`
	RouteName      string `json:"route_name" binding:"max=128"`
	RouterPath     string `json:"router_path" binding:"max=255"`
	ComponentPath  string `json:"component_path" binding:"max=255"`
	Icon           string `json:"icon" binding:"max=64"`
	Redirect       string `json:"redirect" binding:"max=255"`
	PermissionChar string `json:"permission_char" binding:"max=128"`
	Category       string `json:"category" binding:"max=64"`
	Sort           int32  `json:"sort"`
	KeepAlive      bool   `json:"keep_alive"`
	Status         int8   `json:"status"`
	Description    string `json:"description" binding:"max=255"`
}

// MenuItem 表示后台菜单列表和详情响应。
type MenuItem struct {
	ID             uint64 `json:"id"`
	ParentID       uint64 `json:"parent_id"`
	Name           string `json:"name"`
	Type           int8   `json:"type"`
	RouteName      string `json:"route_name"`
	RouterPath     string `json:"router_path"`
	ComponentPath  string `json:"component_path"`
	Icon           string `json:"icon"`
	Redirect       string `json:"redirect"`
	PermissionChar string `json:"permission_char"`
	Category       string `json:"category"`
	Sort           int32  `json:"sort"`
	KeepAlive      bool   `json:"keep_alive"`
	Status         int8   `json:"status"`
	Description    string `json:"description"`
}

