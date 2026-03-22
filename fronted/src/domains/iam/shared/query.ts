// buildDateRangeQuery 统一把日期范围组件值转换成列表接口参数。
export const buildDateRangeQuery = (dateRange: [string, string] | null) => {
  if (!dateRange) {
    return {}
  }

  const [startDate, endDate] = dateRange
  return {
    end_date: endDate || undefined,
    start_date: startDate || undefined,
  }
}
