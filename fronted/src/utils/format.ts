export const formatBytes = (value: number) => {
  if (!value) {
    return '0 B'
  }

  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = value
  let unitIndex = 0

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex += 1
  }

  return `${size.toFixed(size >= 10 ? 0 : 1)} ${units[unitIndex]}`
}

export const formatStorageUsage = (used: number, total: number) => {
  // 统一空间展示格式，避免列表页和详情页各自拼接字符串。
  return `${formatBytes(used)} / ${formatBytes(total)}`
}

export const formatMenuType = (value: number) => {
  if (value === 1) {
    return '目录'
  }
  if (value === 2) {
    return '页面'
  }
  return '动作'
}


