//go:build linux

package system

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type linuxSystem struct{}

func newSystemController() SystemController {
	return &linuxSystem{}
}

func (s *linuxSystem) GetUptime(ctx context.Context) int64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	parts := strings.Fields(string(data))
	if len(parts) == 0 {
		return 0
	}
	seconds, _ := strconv.ParseFloat(parts[0], 64)
	return int64(seconds)
}

func (s *linuxSystem) GetMemoryInfo(ctx context.Context) (string, string, string, string) {
	var total, free, used uint64
	var percent float64

	data, err := os.ReadFile("/proc/meminfo")
	if err == nil {
		var memTotal, memAvailable uint64
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			val, _ := strconv.ParseUint(fields[1], 10, 64)
			switch fields[0] {
			case "MemTotal:":
				memTotal = val * 1024
			case "MemAvailable:":
				memAvailable = val * 1024
			}
		}
		if memTotal > 0 {
			used = memTotal - memAvailable
			free = memAvailable
			total = memTotal
			percent = float64(used) / float64(total) * 100
		}
	}

	return fmt.Sprintf("%.2f GB", float64(total)/1024/1024/1024),
		fmt.Sprintf("%.2f GB", float64(free)/1024/1024/1024),
		fmt.Sprintf("%.2f GB", float64(used)/1024/1024/1024),
		fmt.Sprintf("%.1f%%", percent)
}

func (s *linuxSystem) GetDiskInfo(ctx context.Context) string {
	var result strings.Builder

	out, err := exec.CommandContext(ctx, "df", "-h").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		for i, line := range lines {
			if i == 0 {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 6 {
				result.WriteString(fmt.Sprintf("%-10s %8s / %-8s (%s used)\n",
					fields[5], fields[2], fields[1], fields[4]))
			}
		}
	}

	if result.Len() == 0 {
		return "N/A\n"
	}
	return result.String()
}

func (s *linuxSystem) GetNetworkInfo(ctx context.Context) string {
	var result strings.Builder

	out, err := exec.CommandContext(ctx, "ip", "-4", "addr", "show").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					ip := strings.Split(parts[1], "/")[0]
					if ip != "127.0.0.1" {
						result.WriteString(fmt.Sprintf("%s\n", ip))
					}
				}
			}
		}
	}

	if result.Len() == 0 {
		return "N/A\n"
	}
	return result.String()
}

func (s *linuxSystem) GetProcessCount(ctx context.Context) int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err == nil {
			count++
		}
	}
	return count
}

func (s *linuxSystem) GetUsers(ctx context.Context) string {
	var result strings.Builder

	data, err := os.ReadFile("/etc/passwd")
	if err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "#") || line == "" {
				continue
			}
			parts := strings.Split(line, ":")
			if len(parts) >= 7 {
				username := parts[0]
				shell := parts[6]
				if shell != "/usr/sbin/nologin" && shell != "/bin/false" && shell != "/sbin/nologin" {
					result.WriteString(fmt.Sprintf("%s (%s)\n", username, shell))
				}
			}
		}
	}

	if result.Len() == 0 {
		return "N/A\n"
	}
	return result.String()
}

func (s *linuxSystem) GetCPUInfo(ctx context.Context) string {
	var result strings.Builder

	data, err := os.ReadFile("/proc/cpuinfo")
	if err == nil {
		lines := strings.Split(string(data), "\n")
		var modelName, cores, threads string
		var cpuCount int

		for _, line := range lines {
			if strings.HasPrefix(line, "processor") {
				cpuCount++
			}
			if strings.HasPrefix(line, "model name") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					modelName = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(line, "cpu cores") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					cores = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(line, "siblings") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					threads = strings.TrimSpace(parts[1])
				}
			}
		}

		if modelName != "" {
			result.WriteString(fmt.Sprintf("Model: %s\n", modelName))
			result.WriteString(fmt.Sprintf("CPUs: %d\n", cpuCount))
			if cores != "" {
				result.WriteString(fmt.Sprintf("Cores per CPU: %s\n", cores))
			}
			if threads != "" {
				result.WriteString(fmt.Sprintf("Threads: %s\n", threads))
			}
		}
	}

	if result.Len() == 0 {
		return "N/A\n"
	}
	return result.String()
}
