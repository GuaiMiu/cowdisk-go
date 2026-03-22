package seed

import (
	adminmodel "backend/internal/domains/iam/model"
	adminrepo "backend/internal/domains/iam/repository"
	identitymodel "backend/internal/domains/identity/model"
	"backend/internal/pkg/password"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultAdminUserID        uint64 = 1
	defaultAdminUsername             = "admin"
	defaultAdminNickname             = "超级管理员"
	defaultAdminEmail                = "admin@cowdisk.local"
	defaultAdminPlainPassword        = "admin123"
)

type permissionSeed struct {
	ID             uint64
	ParentID       uint64
	Name           string
	Type           int8
	RouteName      string
	RouterPath     string
	ComponentPath  string
	Icon           string
	Redirect       string
	Category       string
	PermissionChar string
	Sort           int32
	KeepAlive      bool
	Description    string
}

// permissionSeeds 定义系统内置的层级菜单和权限节点。
var permissionSeeds = []permissionSeed{
	{ID: 90, ParentID: 0, Name: "个人设置", Type: adminmodel.MenuTypeCatalog, RouteName: "admin.settings", RouterPath: "settings", Icon: "settings", Category: "settings", Sort: 90, KeepAlive: true, Description: "个人设置目录"},
	{ID: 91, ParentID: 90, Name: "个人信息", Type: adminmodel.MenuTypePage, RouteName: "admin.settings.profile", RouterPath: "profile", ComponentPath: "/views/settings/ProfileSettingsView.vue", Category: "settings", PermissionChar: "settings:profile:read", Sort: 10, KeepAlive: true, Description: "个人信息页面"},
	{ID: 910, ParentID: 91, Name: "个人信息读取", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:profile:list", Sort: 5, KeepAlive: true, Description: "查看个人信息"},
	{ID: 911, ParentID: 91, Name: "个人信息更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:profile:update", Sort: 10, KeepAlive: true, Description: "更新个人信息"},
	{ID: 912, ParentID: 91, Name: "昵称更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:profile:update_nickname", Sort: 20, KeepAlive: true, Description: "更新个人昵称"},
	{ID: 913, ParentID: 91, Name: "邮箱更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:profile:update_email", Sort: 30, KeepAlive: true, Description: "更新个人邮箱"},
	{ID: 914, ParentID: 91, Name: "头像更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:profile:update_avatar", Sort: 40, KeepAlive: true, Description: "更新个人头像"},
	{ID: 92, ParentID: 90, Name: "安全与登录", Type: adminmodel.MenuTypePage, RouteName: "admin.settings.security", RouterPath: "security", ComponentPath: "/views/settings/SecuritySettingsView.vue", Category: "settings", PermissionChar: "settings:security:read", Sort: 20, KeepAlive: true, Description: "安全与登录页面"},
	{ID: 920, ParentID: 92, Name: "安全设置读取", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:security:list", Sort: 5, KeepAlive: true, Description: "查看当前账号安全设置"},
	{ID: 921, ParentID: 92, Name: "安全设置更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:security:update", Sort: 10, KeepAlive: true, Description: "更新安全与登录设置"},
	{ID: 922, ParentID: 92, Name: "密码更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:security:update_password", Sort: 20, KeepAlive: true, Description: "修改当前账号密码"},
	{ID: 93, ParentID: 90, Name: "登录设备", Type: adminmodel.MenuTypePage, RouteName: "admin.settings.sessions", RouterPath: "sessions", ComponentPath: "/views/settings/SessionSettingsView.vue", Category: "settings", PermissionChar: "settings:sessions:read", Sort: 30, KeepAlive: true, Description: "登录设备页面"},
	{ID: 930, ParentID: 93, Name: "设备列表", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:sessions:list", Sort: 5, KeepAlive: true, Description: "查看登录设备列表"},
	{ID: 931, ParentID: 93, Name: "设备更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:sessions:update", Sort: 10, KeepAlive: true, Description: "更新登录设备状态"},
	{ID: 932, ParentID: 93, Name: "设备踢出", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:sessions:kick", Sort: 20, KeepAlive: true, Description: "踢出指定登录设备"},
	{ID: 933, ParentID: 93, Name: "设备撤销", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:sessions:delete", Sort: 30, KeepAlive: true, Description: "撤销指定登录设备"},
	{ID: 94, ParentID: 90, Name: "偏好设置", Type: adminmodel.MenuTypePage, RouteName: "admin.settings.preferences", RouterPath: "preferences", ComponentPath: "/views/settings/PreferenceSettingsView.vue", Category: "settings", PermissionChar: "settings:preferences:read", Sort: 40, KeepAlive: true, Description: "偏好设置页面"},
	{ID: 940, ParentID: 94, Name: "偏好设置读取", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:preferences:list", Sort: 5, KeepAlive: true, Description: "查看个人偏好设置"},
	{ID: 941, ParentID: 94, Name: "偏好设置更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:preferences:update", Sort: 10, KeepAlive: true, Description: "更新个人偏好设置"},
	{ID: 942, ParentID: 94, Name: "语言偏好更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:preferences:update_locale", Sort: 20, KeepAlive: true, Description: "更新语言偏好"},
	{ID: 943, ParentID: 94, Name: "显示偏好更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:preferences:update_display", Sort: 30, KeepAlive: true, Description: "更新显示偏好"},
	{ID: 944, ParentID: 94, Name: "通知偏好更新", Type: adminmodel.MenuTypeAction, Category: "settings", PermissionChar: "settings:preferences:update_notification", Sort: 40, KeepAlive: true, Description: "更新通知偏好"},
	{ID: 100, ParentID: 0, Name: "系统管理", Type: adminmodel.MenuTypeCatalog, RouteName: "admin.system", RouterPath: "system", Icon: "dashboard", Category: "system", Sort: 100, KeepAlive: true, Description: "系统管理目录"},
	{ID: 111, ParentID: 100, Name: "用户管理", Type: adminmodel.MenuTypePage, RouteName: "admin.system.users", RouterPath: "users", ComponentPath: "/views/system/UserManageView.vue", Category: "system", PermissionChar: "system:user:read", Sort: 10, KeepAlive: true, Description: "用户管理页面"},
	{ID: 1111, ParentID: 111, Name: "用户列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:user:list", Sort: 10, KeepAlive: true, Description: "查看用户列表"},
	{ID: 1112, ParentID: 111, Name: "用户创建", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:user:create", Sort: 20, KeepAlive: true, Description: "新增用户"},
	{ID: 1113, ParentID: 111, Name: "用户更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:user:update", Sort: 30, KeepAlive: true, Description: "编辑用户"},
	{ID: 1114, ParentID: 111, Name: "用户删除", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:user:delete", Sort: 40, KeepAlive: true, Description: "删除用户"},
	{ID: 112, ParentID: 100, Name: "角色管理", Type: adminmodel.MenuTypePage, RouteName: "admin.system.roles", RouterPath: "roles", ComponentPath: "/views/system/RoleManageView.vue", Category: "system", PermissionChar: "system:role:read", Sort: 20, KeepAlive: true, Description: "角色管理页面"},
	{ID: 1121, ParentID: 112, Name: "角色列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:role:list", Sort: 10, KeepAlive: true, Description: "查看角色列表"},
	{ID: 1122, ParentID: 112, Name: "角色创建", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:role:create", Sort: 20, KeepAlive: true, Description: "新增角色"},
	{ID: 1123, ParentID: 112, Name: "角色更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:role:update", Sort: 30, KeepAlive: true, Description: "编辑角色"},
	{ID: 1124, ParentID: 112, Name: "角色删除", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:role:delete", Sort: 40, KeepAlive: true, Description: "删除角色"},
	{ID: 1125, ParentID: 112, Name: "角色授权", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:role:assign", Sort: 50, KeepAlive: true, Description: "分配角色权限"},
	{ID: 113, ParentID: 100, Name: "菜单管理", Type: adminmodel.MenuTypePage, RouteName: "admin.system.menus", RouterPath: "menus", ComponentPath: "/views/system/MenuManageView.vue", Category: "system", PermissionChar: "system:menu:read", Sort: 30, KeepAlive: true, Description: "菜单管理页面"},
	{ID: 1131, ParentID: 113, Name: "菜单列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:menu:list", Sort: 10, KeepAlive: true, Description: "查看菜单列表"},
	{ID: 1132, ParentID: 113, Name: "菜单创建", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:menu:create", Sort: 20, KeepAlive: true, Description: "新增菜单"},
	{ID: 1133, ParentID: 113, Name: "菜单更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:menu:update", Sort: 30, KeepAlive: true, Description: "编辑菜单"},
	{ID: 1134, ParentID: 113, Name: "菜单删除", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:menu:delete", Sort: 40, KeepAlive: true, Description: "删除菜单"},
	{ID: 114, ParentID: 100, Name: "系统配置", Type: adminmodel.MenuTypePage, RouteName: "admin.system.config", RouterPath: "config", ComponentPath: "/views/system/SystemConfigView.vue", Icon: "settings", Category: "system", PermissionChar: "system:config:read", Sort: 40, KeepAlive: true, Description: "系统配置页面"},
	{ID: 1140, ParentID: 114, Name: "系统配置列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:list", Sort: 5, KeepAlive: true, Description: "查看系统配置列表"},
	{ID: 1141, ParentID: 114, Name: "系统配置更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:update", Sort: 10, KeepAlive: true, Description: "更新系统配置"},
	{ID: 1142, ParentID: 114, Name: "存储配置更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:update_storage", Sort: 20, KeepAlive: true, Description: "更新存储配置"},
	{ID: 1143, ParentID: 114, Name: "安全配置更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:update_security", Sort: 30, KeepAlive: true, Description: "更新安全配置"},
	{ID: 1144, ParentID: 114, Name: "上传配置更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:update_upload", Sort: 40, KeepAlive: true, Description: "更新上传配置"},
	{ID: 1145, ParentID: 114, Name: "站点展示配置更新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:config:update_site_display", Sort: 50, KeepAlive: true, Description: "更新站点展示配置"},
	{ID: 115, ParentID: 100, Name: "系统日志", Type: adminmodel.MenuTypePage, RouteName: "admin.system.logs", RouterPath: "logs", ComponentPath: "/views/system/SystemLogsView.vue", Category: "system", PermissionChar: "system:logs:read", Sort: 50, KeepAlive: true, Description: "系统日志页面"},
	{ID: 1150, ParentID: 115, Name: "系统日志列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:logs:list", Sort: 5, KeepAlive: true, Description: "查看系统日志列表"},
	{ID: 1151, ParentID: 115, Name: "系统日志导出", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:logs:export", Sort: 10, KeepAlive: true, Description: "导出系统日志"},
	{ID: 1152, ParentID: 115, Name: "系统日志清理", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:logs:delete", Sort: 20, KeepAlive: true, Description: "清理系统日志"},
	{ID: 1153, ParentID: 115, Name: "审计日志读取", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:logs:audit_read", Sort: 30, KeepAlive: true, Description: "读取审计日志"},
	{ID: 116, ParentID: 100, Name: "系统信息", Type: adminmodel.MenuTypePage, RouteName: "admin.system.info", RouterPath: "info", ComponentPath: "/views/system/SystemInfoView.vue", Category: "system", PermissionChar: "system:info:read", Sort: 60, KeepAlive: true, Description: "系统信息页面"},
	{ID: 1160, ParentID: 116, Name: "系统信息列表", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:info:list", Sort: 5, KeepAlive: true, Description: "查看系统信息列表"},
	{ID: 1161, ParentID: 116, Name: "系统信息刷新", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:info:refresh", Sort: 10, KeepAlive: true, Description: "刷新系统信息"},
	{ID: 1162, ParentID: 116, Name: "系统信息导出", Type: adminmodel.MenuTypeAction, Category: "system", PermissionChar: "system:info:export", Sort: 20, KeepAlive: true, Description: "导出系统信息"},
	{ID: 200, ParentID: 0, Name: "网盘空间", Type: adminmodel.MenuTypeCatalog, RouteName: "disk", RouterPath: "disk", Category: "disk", Sort: 200, KeepAlive: true, Description: "网盘功能目录"},
	{ID: 201, ParentID: 200, Name: "文件管理", Type: adminmodel.MenuTypePage, RouteName: "disk.file", RouterPath: "files", ComponentPath: "/views/disk/FileView.vue", Category: "disk", PermissionChar: "disk:file:read", Sort: 10, KeepAlive: true, Description: "文件管理页面"},
	{ID: 2011, ParentID: 201, Name: "文件列表", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:list", Sort: 10, KeepAlive: true, Description: "查看文件列表"},
	{ID: 2012, ParentID: 201, Name: "新建目录", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:create_dir", Sort: 20, KeepAlive: true, Description: "新建目录"},
	{ID: 2013, ParentID: 201, Name: "上传文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:upload", Sort: 30, KeepAlive: true, Description: "上传文件"},
	{ID: 2014, ParentID: 201, Name: "编辑文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:update", Sort: 40, KeepAlive: true, Description: "编辑文件"},
	{ID: 2015, ParentID: 201, Name: "移动文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:move", Sort: 50, KeepAlive: true, Description: "移动文件"},
	{ID: 2016, ParentID: 201, Name: "删除文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:delete", Sort: 60, KeepAlive: true, Description: "删除文件"},
	{ID: 2017, ParentID: 201, Name: "下载文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:file:download", Sort: 70, KeepAlive: true, Description: "下载文件"},
	{ID: 202, ParentID: 200, Name: "分享管理", Type: adminmodel.MenuTypePage, RouteName: "disk.share", RouterPath: "share", ComponentPath: "/views/disk/ShareView.vue", Category: "disk", PermissionChar: "disk:share:read", Sort: 20, KeepAlive: true, Description: "分享管理页面"},
	{ID: 2021, ParentID: 202, Name: "分享列表", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:share:list", Sort: 10, KeepAlive: true, Description: "查看分享列表"},
	{ID: 2022, ParentID: 202, Name: "创建分享", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:share:create", Sort: 20, KeepAlive: true, Description: "创建分享"},
	{ID: 2023, ParentID: 202, Name: "更新分享", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:share:update", Sort: 30, KeepAlive: true, Description: "更新分享"},
	{ID: 2024, ParentID: 202, Name: "删除分享", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:share:delete", Sort: 40, KeepAlive: true, Description: "删除分享"},
	{ID: 203, ParentID: 200, Name: "回收站", Type: adminmodel.MenuTypePage, RouteName: "disk.trash", RouterPath: "trash", ComponentPath: "/views/disk/TrashView.vue", Category: "disk", PermissionChar: "disk:trash:read", Sort: 30, KeepAlive: true, Description: "回收站页面"},
	{ID: 2031, ParentID: 203, Name: "回收站列表", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:trash:list", Sort: 10, KeepAlive: true, Description: "查看回收站"},
	{ID: 2032, ParentID: 203, Name: "恢复文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:trash:restore", Sort: 20, KeepAlive: true, Description: "恢复回收站文件"},
	{ID: 2033, ParentID: 203, Name: "删除文件", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:trash:delete", Sort: 30, KeepAlive: true, Description: "删除回收站文件"},
	{ID: 2034, ParentID: 203, Name: "清空回收站", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:trash:clear", Sort: 40, KeepAlive: true, Description: "清空回收站"},
	{ID: 204, ParentID: 200, Name: "上传管理", Type: adminmodel.MenuTypePage, RouteName: "disk.upload", RouterPath: "upload", ComponentPath: "/views/disk/UploadView.vue", Category: "disk", PermissionChar: "disk:upload:read", Sort: 40, KeepAlive: true, Description: "上传管理页面"},
	{ID: 2041, ParentID: 204, Name: "上传初始化", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:upload:init", Sort: 10, KeepAlive: true, Description: "初始化上传任务"},
	{ID: 2042, ParentID: 204, Name: "上传分片", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:upload:part", Sort: 20, KeepAlive: true, Description: "上传文件分片"},
	{ID: 2043, ParentID: 204, Name: "上传状态", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:upload:status", Sort: 30, KeepAlive: true, Description: "查看上传状态"},
	{ID: 2044, ParentID: 204, Name: "上传完成", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:upload:finalize", Sort: 40, KeepAlive: true, Description: "完成上传任务"},
	{ID: 2045, ParentID: 204, Name: "取消上传", Type: adminmodel.MenuTypeAction, Category: "disk", PermissionChar: "disk:upload:cancel", Sort: 50, KeepAlive: true, Description: "取消上传任务"},
}

// Seed 初始化内置角色、权限和角色授权。
func Seed(db *gorm.DB) error {
	// 事务内初始化，避免中途失败留下半套 RBAC 数据。
	return db.Transaction(func(tx *gorm.DB) error {
		defaultAdminPasswordHash, err := password.Hash(defaultAdminPlainPassword)
		if err != nil {
			return err
		}

		menus := make([]adminmodel.Menu, 0, len(permissionSeeds))
		for _, item := range permissionSeeds {
			menus = append(menus, adminmodel.Menu{
				ID:             item.ID,
				ParentID:       item.ParentID,
				Name:           item.Name,
				Type:           item.Type,
				RouteName:      item.RouteName,
				RouterPath:     item.RouterPath,
				ComponentPath:  item.ComponentPath,
				Icon:           item.Icon,
				Redirect:       item.Redirect,
				Category:       item.Category,
				PermissionChar: item.PermissionChar,
				Sort:           item.Sort,
				KeepAlive:      item.KeepAlive,
				Status:         1,
				Description:    item.Description,
			})
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&menus).Error; err != nil {
			return err
		}

		roles := []adminmodel.Role{
			// 管理员角色通过菜单授权获得能力，不再内置全局通配权限。
			{ID: adminrepo.DefaultAdminRoleID, Name: "管理员", PermissionChar: "", Status: 1, Description: "系统管理员角色"},
			{ID: adminrepo.DefaultUserRoleID, Name: "普通用户", PermissionChar: "", Status: 1, Description: "默认普通用户角色"},
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "permission_char", "status", "description", "updated_at"}),
		}).Create(&roles).Error; err != nil {
			return err
		}

		defaultAdminUser := identitymodel.User{
			ID:           defaultAdminUserID,
			Username:     defaultAdminUsername,
			Nickname:     defaultAdminNickname,
			Email:        defaultAdminEmail,
			PasswordHash: defaultAdminPasswordHash,
			IsSuperuser:  true,
			Status:       1,
			CreatedBy:    defaultAdminUserID,
			UpdatedBy:    defaultAdminUserID,
		}
		// 默认超级管理员仅在账号不存在时创建，避免每次启动都重置用户密码。
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&defaultAdminUser).Error; err != nil {
			return err
		}

		roleMenus := make([]adminmodel.RoleMenu, 0, len(permissionSeeds)*2)
		for _, item := range permissionSeeds {
			// 管理员默认拥有全部权限节点。
			roleMenus = append(roleMenus, adminmodel.RoleMenu{RoleID: adminrepo.DefaultAdminRoleID, MenuID: item.ID})
			// 普通用户默认拥有个人设置和网盘相关权限。
			if item.Category == "disk" || item.Category == "settings" {
				roleMenus = append(roleMenus, adminmodel.RoleMenu{RoleID: adminrepo.DefaultUserRoleID, MenuID: item.ID})
			}
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&roleMenus).Error; err != nil {
			return err
		}
		defaultUserRole := adminmodel.UserRole{
			UserID: defaultAdminUserID,
			RoleID: adminrepo.DefaultAdminRoleID,
		}
		// 默认管理员始终补齐管理员角色，保证新库启动后可直接登录后台。
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&defaultUserRole).Error; err != nil {
			return err
		}
		return nil
	})
}
