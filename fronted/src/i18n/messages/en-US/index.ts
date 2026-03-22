import menuManagement from './menu-management'
import roleManagement from './role-management'
import shared from './shared'
import userManagement from './user-management'

// 按领域合并语言包，避免单文件持续膨胀。
export default {
  ...shared,
  ...userManagement,
  ...roleManagement,
  ...menuManagement,
}


