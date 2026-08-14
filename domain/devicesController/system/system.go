package system

import "context"

type SystemController interface {
	GetUptime(ctx context.Context) int64
	GetMemoryInfo(ctx context.Context) (total, free, used, percent string)
	GetDiskInfo(ctx context.Context) string
	GetNetworkInfo(ctx context.Context) string
	GetProcessCount(ctx context.Context) int
	GetUsers(ctx context.Context) string
	GetCPUInfo(ctx context.Context) string
}

func New() SystemController {
	return newSystemController()
}
