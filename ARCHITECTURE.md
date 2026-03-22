# Architecture

## 目录约定

### 后端
- `backend/internal/domains/identity`
  - 用户、登录、注册、密码找回、偏好、安全设置、二次验证、会话。
- `backend/internal/domains/iam`
  - 角色、菜单、用户角色绑定、后台访问控制与管理接口。
- `backend/internal/domains/storage`
  - 文件、分享、回收站、上传与存储后端。
- `backend/internal/domains/system`
  - 系统配置、系统日志、系统信息。

### 前端
- `fronted/src/app`
  - 应用壳层：路由装配、后台 layout、错误页。
- `fronted/src/domains/identity`
  - 登录注册、账号设置、安全与登录、设备会话、账号偏好。
- `fronted/src/domains/iam`
  - 用户管理、角色管理、菜单管理。
- `fronted/src/domains/storage`
  - 文件、回收站、共享链接。
- `fronted/src/domains/system`
  - 系统配置、系统日志、系统信息。

## 归属原则
- `user` 主模型归 `identity`，不要再放到 `iam`。
- “设置”只是导航分组，不是源码一级目录。
- `shared` / `pkg` 只放真正跨领域复用的基础能力，不放领域业务代码。
- 新增功能时，优先判断它属于哪个领域，再决定 handler、service、repository 或 api、store、view 的落点。
