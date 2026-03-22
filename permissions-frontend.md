# 前端权限实现规范

这份文档约束前端权限的最小实现方式，目标是：

- 页面访问有统一入口
- 按钮显隐有统一写法
- 菜单显示不过度重复判断
- 不引入过重的 ACL 框架

---

## 一、权限来源

前端权限来源统一是登录后拉取的权限列表：

- `authStore.permissions`

文件：

- `fronted/src/app/admin/stores/modules/auth.ts`

统一权限判断入口：

- `fronted/src/app/admin/composables/usePermission.ts`

提供四个方法：

- `hasPerm(permission)`
- `hasAnyPerm(permissions)`
- `hasAllPerm(permissions)`
- `canAccess(permissionOrPermissions)`

---

## 二、四个方法的职责

### 1. `hasPerm(permission)`

用途：

- 判断是否拥有单个权限

适用场景：

- 单个按钮
- 单个开关
- 单个操作项

示例：

```ts
hasPerm('system:user:create')
hasPerm('system:user:update')
hasPerm('system:user:delete')
```

---

### 2. `hasAnyPerm(permissions)`

用途：

- 一组权限里命中任意一个即通过

适用场景：

- 操作列是否显示
- 批量操作栏是否显示
- 一个功能区里只要有任一动作可用就显示

示例：

```ts
hasAnyPerm(['system:user:update', 'system:user:delete'])
hasAnyPerm(['system:role:update', 'system:role:assign'])
```

---

### 3. `hasAllPerm(permissions)`

用途：

- 一组权限必须全部具备才通过

适用场景：

- 严格的复合能力判断
- 一个区块要求多个前置权限同时满足

示例：

```ts
hasAllPerm(['system:config:read', 'system:config:update'])
```

---

### 4. `canAccess(permissionOrPermissions)`

用途：

- 给页面访问和通用判断提供统一入口

规则：

- 不传值：默认 `true`
- 传单个字符串：按单权限判断
- 传数组：按全部权限判断

适用场景：

- 路由访问判断
- 通用页面守卫
- 以后可能新增的权限门组件

示例：

```ts
canAccess('system:user:read')
canAccess(['system:user:read', 'system:role:read'])
```

---

## 三、不同层级怎么用

### 1. 路由级

目标：

- 控制页面能不能进入

规则：

- 每个页面统一使用一个 `read` 权限
- 路由 `meta.permission` 只写页面读权限
- 路由守卫只处理“能不能进”，不处理按钮动作

示例：

```ts
meta: {
  titleKey: 'route.users',
  sectionKey: 'nav.system',
  permission: 'system:user:read',
}
```

推荐权限：

- `/settings/profile` -> `settings:profile:read`
- `/settings/security` -> `settings:security:read`
- `/settings/sessions` -> `settings:sessions:read`
- `/settings/preferences` -> `settings:preferences:read`
- `/system/users` -> `system:user:read`
- `/system/roles` -> `system:role:read`
- `/system/menus` -> `system:menu:read`

结论：

- 路由层只判断 `read`

---

### 2. 按钮级

目标：

- 控制按钮、开关、行内动作、批量动作是否显示或可用

规则：

- 单个动作：`hasPerm`
- 按钮组/操作列：`hasAnyPerm`
- 不建议在模板里直接写 `authStore.permissions.includes(...)`

示例：

```ts
const canCreateUser = computed(() => hasPerm('system:user:create'))
const canUpdateUser = computed(() => hasPerm('system:user:update'))
const canDeleteUser = computed(() => hasPerm('system:user:delete'))
const canManageUsers = computed(() => hasAnyPerm(['system:user:update', 'system:user:delete']))
```

对应模板：

```vue
<BaseButton v-if="canCreateUser" />

<template v-if="canManageUsers" #actions="{ row }">
  ...
</template>
```

结论：

- 按钮级权限不要抽成魔法系统，页面内显式写最稳

---

### 3. 区块级

目标：

- 控制操作区、卡片、批量工具栏、某一段表单是否显示

规则：

- 任一能力即可显示：`hasAnyPerm`
- 必须全部能力满足：`hasAllPerm`

示例：

```ts
const canShowBulkActions = computed(() =>
  hasAnyPerm(['system:user:update', 'system:user:delete']),
)

const canShowAdvancedConfig = computed(() =>
  hasAllPerm(['system:config:read', 'system:config:update']),
)
```

---

### 4. 菜单级

目标：

- 控制左侧菜单是否显示

规则：

- 以后端返回菜单树为主
- 前端不额外复制一套复杂菜单权限系统
- 前端权限判断只作为兜底，不作为主数据源

原因：

- 菜单本来就是后端权限裁剪后的结果
- 前端再重算一遍，容易和后端不一致

结论：

- 菜单显隐以 `menuTree` 为准
- 页面访问以路由守卫为准
- 按钮动作以 `usePermission` 为准

---

## 四、推荐命名规则

页面统一：

- `xxx:read`

典型 CRUD 动作：

- `xxx:list`
- `xxx:create`
- `xxx:update`
- `xxx:delete`

特殊动作再单独补：

- `assign`
- `export`
- `refresh`
- `kick`
- `restore`
- `clear`

示例：

- `system:user:read`
- `system:user:create`
- `system:user:update`
- `system:user:delete`
- `system:role:assign`
- `system:logs:export`

---

## 五、当前项目的推荐实践

### 路由层

- 一律只校验 `read`

### 页面层

- 使用 `usePermission()`
- 通过 `computed` 明确声明权限语义

示例：

```ts
const canCreateUser = computed(() => hasPerm('system:user:create'))
const canDeleteUser = computed(() => hasPerm('system:user:delete'))
const canManageUsers = computed(() => hasAnyPerm(['system:user:update', 'system:user:delete']))
```

### 模板层

- 用 `v-if` 控制显示
- 用 `:disabled` 控制禁用

示例：

```vue
<BaseButton v-if="canCreateUser" />
<BaseSwitch :disabled="!canUpdateUser" />
```

---

## 六、不推荐的写法

### 1. 页面里到处直接写原始 includes

不推荐：

```ts
authStore.permissions.includes('system:user:create')
```

原因：

- 语义弱
- 重复多
- 后面不好统一调整

---

### 2. 路由层直接判断 create/update/delete

不推荐：

- 把动作权限写进路由守卫

原因：

- 路由只该决定能不能进入页面
- 动作能力应留给页面内部

---

### 3. 菜单、路由、按钮三套规则完全分裂

不推荐：

- 菜单自己一套
- 路由自己一套
- 页面按钮再自己乱写一套

推荐：

- 菜单：以后端菜单树为准
- 路由：统一 `read`
- 按钮：统一 `usePermission`

---

## 七、一句话规范

- 路由管进不进
- 按钮管能不能做
- 菜单以后端为准
- 区块用 `hasAnyPerm / hasAllPerm`
- 页面统一通过 `usePermission` 判断
