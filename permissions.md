# 权限清单

> 基于当前 `backend/internal/modules/admin/seed/seed.go` 整理。

## 设置

### 个人信息

- 页面：`settings:profile:read`
- 列表：`settings:profile:list`
- 更新：`settings:profile:update`
- 更新昵称：`settings:profile:update_nickname`
- 更新邮箱：`settings:profile:update_email`
- 更新头像：`settings:profile:update_avatar`

### 安全与登录

- 页面：`settings:security:read`
- 列表：`settings:security:list`
- 更新：`settings:security:update`
- 修改密码：`settings:security:update_password`

### 登录设备

- 页面：`settings:sessions:read`
- 列表：`settings:sessions:list`
- 更新：`settings:sessions:update`
- 踢出设备：`settings:sessions:kick`
- 撤销设备：`settings:sessions:delete`

### 偏好设置

- 页面：`settings:preferences:read`
- 列表：`settings:preferences:list`
- 更新：`settings:preferences:update`
- 更新语言偏好：`settings:preferences:update_locale`
- 更新显示偏好：`settings:preferences:update_display`
- 更新通知偏好：`settings:preferences:update_notification`

## 系统管理

### 用户管理

- 页面：`system:user:read`
- 列表：`system:user:list`
- 创建：`system:user:create`
- 更新：`system:user:update`
- 删除：`system:user:delete`

### 角色管理

- 页面：`system:role:read`
- 列表：`system:role:list`
- 创建：`system:role:create`
- 更新：`system:role:update`
- 删除：`system:role:delete`
- 授权：`system:role:assign`

### 菜单管理

- 页面：`system:menu:read`
- 列表：`system:menu:list`
- 创建：`system:menu:create`
- 更新：`system:menu:update`
- 删除：`system:menu:delete`

### 系统配置

- 页面：`system:config:read`
- 列表：`system:config:list`
- 更新：`system:config:update`
- 更新存储配置：`system:config:update_storage`
- 更新安全配置：`system:config:update_security`
- 更新上传配置：`system:config:update_upload`
- 更新站点展示配置：`system:config:update_site_display`

### 系统日志

- 页面：`system:logs:read`
- 列表：`system:logs:list`
- 导出：`system:logs:export`
- 删除/清理：`system:logs:delete`
- 读取审计日志：`system:logs:audit_read`

### 系统信息

- 页面：`system:info:read`
- 列表：`system:info:list`
- 刷新：`system:info:refresh`
- 导出：`system:info:export`

## 网盘空间

### 文件管理

- 页面：`disk:file:read`
- 列表：`disk:file:list`
- 新建目录：`disk:file:create_dir`
- 上传文件：`disk:file:upload`
- 更新文件：`disk:file:update`
- 移动文件：`disk:file:move`
- 删除文件：`disk:file:delete`
- 下载文件：`disk:file:download`

### 分享管理

- 页面：`disk:share:read`
- 列表：`disk:share:list`
- 创建：`disk:share:create`
- 更新：`disk:share:update`
- 删除：`disk:share:delete`

### 回收站

- 页面：`disk:trash:read`
- 列表：`disk:trash:list`
- 恢复：`disk:trash:restore`
- 删除：`disk:trash:delete`
- 清空：`disk:trash:clear`

### 上传管理

- 页面：`disk:upload:read`
- 初始化：`disk:upload:init`
- 分片上传：`disk:upload:part`
- 状态查询：`disk:upload:status`
- 完成上传：`disk:upload:finalize`
- 取消上传：`disk:upload:cancel`
