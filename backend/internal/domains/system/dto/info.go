package dto

// SystemInfoResponse 定义系统信息接口的统一返回结构。
type SystemInfoResponse struct {
	App      AppInfo      `json:"app"`
	Runtime  RuntimeInfo  `json:"runtime"`
	Host     HostInfo     `json:"host"`
	Resource ResourceInfo `json:"resource"`
	Database StatusInfo   `json:"database"`
	Redis    StatusInfo   `json:"redis"`
}

type AppInfo struct {
	Name          string `json:"name"`
	GinMode       string `json:"gin_mode"`
	DBDriver      string `json:"db_driver"`
	StartedAt     string `json:"started_at"`
	ServerTime    string `json:"server_time"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

type RuntimeInfo struct {
	GoVersion       string `json:"go_version"`
	GOOS            string `json:"goos"`
	GOARCH          string `json:"goarch"`
	HeapAllocMB     uint64 `json:"heap_alloc_mb"`
	RuntimeSystemMB uint64 `json:"runtime_system_mb"`
}

type HostInfo struct {
	Hostname        string `json:"hostname"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	KernelVersion   string `json:"kernel_version"`
}

type ResourceInfo struct {
	NumCPU            int    `json:"num_cpu"`
	CPUUsagePercent   string `json:"cpu_usage_percent"`
	MemoryTotalMB     uint64 `json:"memory_total_mb"`
	MemoryAvailableMB uint64 `json:"memory_available_mb"`
	MemoryUsedMB      uint64 `json:"memory_used_mb"`
}

type StatusInfo struct {
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

