package service

import (
	"strings"
	"time"

	"backend/internal/errs"
)

const listQueryDateLayout = "2006-01-02"

func parseListDateRange(startDate string, endDate string) (*time.Time, *time.Time, error) {
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)

	var createdFrom *time.Time
	if startDate != "" {
		start, err := time.ParseInLocation(listQueryDateLayout, startDate, time.Local)
		if err != nil {
			return nil, nil, errs.NewMsg(errs.CodeInvalidParams, "invalid start_date")
		}
		// 开始时间按当天 00:00:00 过滤，和前端日期选择器的日粒度保持一致。
		createdFrom = &start
	}

	var createdTo *time.Time
	if endDate != "" {
		end, err := time.ParseInLocation(listQueryDateLayout, endDate, time.Local)
		if err != nil {
			return nil, nil, errs.NewMsg(errs.CodeInvalidParams, "invalid end_date")
		}
		end = end.AddDate(0, 0, 1)
		// 结束时间转成次日零点的开区间，避免数据库方言差异导致当天尾部数据漏掉。
		createdTo = &end
	}

	if createdFrom != nil && createdTo != nil && !createdFrom.Before(*createdTo) {
		return nil, nil, errs.NewMsg(errs.CodeInvalidParams, "start_date must be before end_date")
	}

	return createdFrom, createdTo, nil
}
