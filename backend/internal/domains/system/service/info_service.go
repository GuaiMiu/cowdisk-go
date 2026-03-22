package service

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"backend/internal/domains/system/dto"
	"backend/internal/domains/system/repository"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type InfoService interface {
	GetInfo() (dto.SystemInfoResponse, error)
}

type InfoServiceConfig struct {
	AppName   string
	DBDriver  string
	GinMode   string
	StartedAt time.Time
}

type infoService struct {
	config     InfoServiceConfig
	infoRepo   repository.InfoRepository
	pingTimout time.Duration
}

func NewInfoService(infoRepo repository.InfoRepository, config InfoServiceConfig) InfoService {
	return &infoService{
		config:     config,
		infoRepo:   infoRepo,
		pingTimout: 800 * time.Millisecond,
	}
}

func (s *infoService) GetInfo() (dto.SystemInfoResponse, error) {
	now := time.Now()
	var runtimeMem runtime.MemStats
	runtime.ReadMemStats(&runtimeMem)
	resourceInfo := dto.ResourceInfo{
		NumCPU: runtime.NumCPU(),
	}

	if cpuUsage, err := cpu.Percent(0, false); err == nil && len(cpuUsage) > 0 {
		// 资源卡片展示宿主机整体 CPU 使用率，保留一位小数便于快速排查。
		resourceInfo.CPUUsagePercent = fmt.Sprintf("%.1f%%", cpuUsage[0])
	}

	if memoryStat, err := mem.VirtualMemory(); err == nil {
		resourceInfo.MemoryTotalMB = memoryStat.Total / 1024 / 1024
		resourceInfo.MemoryAvailableMB = memoryStat.Available / 1024 / 1024
		resourceInfo.MemoryUsedMB = memoryStat.Used / 1024 / 1024
	}

	hostInfo := dto.HostInfo{}
	if hostStat, err := host.Info(); err == nil {
		hostInfo.Hostname = hostStat.Hostname
		hostInfo.Platform = hostStat.Platform
		hostInfo.PlatformVersion = hostStat.PlatformVersion
		hostInfo.KernelVersion = hostStat.KernelVersion
	}

	return dto.SystemInfoResponse{
		App: dto.AppInfo{
			Name:          strings.TrimSpace(s.config.AppName),
			GinMode:       strings.TrimSpace(s.config.GinMode),
			DBDriver:      strings.TrimSpace(s.config.DBDriver),
			StartedAt:     s.config.StartedAt.Format(time.RFC3339),
			ServerTime:    now.Format(time.RFC3339),
			UptimeSeconds: int64(now.Sub(s.config.StartedAt).Seconds()),
		},
		Runtime: dto.RuntimeInfo{
			GoVersion:       runtime.Version(),
			GOOS:            runtime.GOOS,
			GOARCH:          runtime.GOARCH,
			HeapAllocMB:     runtimeMem.Alloc / 1024 / 1024,
			RuntimeSystemMB: runtimeMem.Sys / 1024 / 1024,
		},
		Host:     hostInfo,
		Resource: resourceInfo,
		Database: s.probeDatabase(),
		Redis:    s.probeRedis(),
	}, nil
}

func (s *infoService) probeDatabase() dto.StatusInfo {
	ctx, cancel := context.WithTimeout(context.Background(), s.pingTimout)
	defer cancel()

	if err := s.infoRepo.PingDatabase(ctx); err != nil {
		return dto.StatusInfo{
			Enabled: true,
			Status:  "down",
			Message: err.Error(),
		}
	}

	return dto.StatusInfo{
		Enabled: true,
		Status:  "up",
		Message: "database connection is healthy",
	}
}

func (s *infoService) probeRedis() dto.StatusInfo {
	if !s.infoRepo.RedisEnabled() {
		return dto.StatusInfo{
			Enabled: false,
			Status:  "disabled",
			Message: "redis is disabled",
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.pingTimout)
	defer cancel()

	if err := s.infoRepo.PingRedis(ctx); err != nil {
		return dto.StatusInfo{
			Enabled: true,
			Status:  "down",
			Message: err.Error(),
		}
	}

	return dto.StatusInfo{
		Enabled: true,
		Status:  "up",
		Message: "redis connection is healthy",
	}
}

