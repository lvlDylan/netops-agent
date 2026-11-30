package collector

import "time"

type Identity struct {
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	Platform     string `json:"platform"`
	Arch         string `json:"arch"`
	IPAddress    string `json:"ip_address"`
	AgentVersion string `json:"agent_version"`
	CPUCores     int    `json:"cpu_cores"`
}

type CPUMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
}

type MemoryMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
	UsedBytes    uint64  `json:"used_bytes"`
	TotalBytes   uint64  `json:"total_bytes"`
}

type DiskMetrics struct {
	MountPoint   string  `json:"mount_point"`
	UsagePercent float64 `json:"usage_percent"`
	UsedBytes    uint64  `json:"used_bytes"`
	TotalBytes   uint64  `json:"total_bytes"`
}

type Metrics struct {
	UptimeSeconds uint64        `json:"uptime_seconds"`
	CPU           CPUMetrics    `json:"cpu"`
	Memory        MemoryMetrics `json:"memory"`
	Disk          []DiskMetrics `json:"disk"`
}

type Payload struct {
	DeviceID string    `json:"device_id"`
	SendAt   time.Time `json:"send_at"`
	Metrics  Metrics   `json:"metrics"`
}
