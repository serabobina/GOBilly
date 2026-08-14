//go:build windows

package system

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetTickCount64       = kernel32.NewProc("GetTickCount64")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

type memoryStatusEx struct {
	cbLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

type windowsSystem struct{}

func newSystemController() SystemController {
	return &windowsSystem{}
}

func runPS(ctx context.Context, script string) (string, error) {
	fullScript := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " + script
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", fullScript)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()

	validUTF8 := strings.ToValidUTF8(string(out), "")
	return strings.ReplaceAll(validUTF8, "\r", ""), err
}

func (s *windowsSystem) GetUptime(ctx context.Context) int64 {

	ret, _, _ := procGetTickCount64.Call()
	return int64(ret / 1000)
}

func (s *windowsSystem) GetMemoryInfo(ctx context.Context) (string, string, string, string) {
	var mem memoryStatusEx
	mem.cbLength = uint32(unsafe.Sizeof(mem))

	ret, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem)))
	if ret != 0 {
		total := mem.ullTotalPhys
		free := mem.ullAvailPhys
		used := total - free
		percent := float64(used) / float64(total) * 100

		return fmt.Sprintf("%.2f GB", float64(total)/1024/1024/1024),
			fmt.Sprintf("%.2f GB", float64(free)/1024/1024/1024),
			fmt.Sprintf("%.2f GB", float64(used)/1024/1024/1024),
			fmt.Sprintf("%.1f%%", percent)
	}

	return "N/A", "N/A", "N/A", "N/A"
}

func (s *windowsSystem) GetDiskInfo(ctx context.Context) string {
	var result strings.Builder
	script := `Get-WmiObject Win32_LogicalDisk -Filter "DriveType=3" | ForEach-Object { "$($_.DeviceID)|$($_.Size)|$($_.FreeSpace)" }`

	out, err := runPS(ctx, script)
	if err == nil {
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			parts := strings.Split(strings.TrimSpace(line), "|")
			if len(parts) == 3 {
				device := parts[0]
				size, _ := strconv.ParseUint(parts[1], 10, 64)
				free, _ := strconv.ParseUint(parts[2], 10, 64)
				if size > 0 {
					used := size - free
					percent := float64(used) / float64(size) * 100
					result.WriteString(fmt.Sprintf("%-3s %.1fGB / %.1fGB (%.1f%%)\n",
						device, float64(used)/1024/1024/1024, float64(size)/1024/1024/1024, percent))
				}
			}
		}
	}

	if result.Len() == 0 {
		return "N/A"
	}
	return strings.TrimSpace(result.String())
}

func (s *windowsSystem) GetNetworkInfo(ctx context.Context) string {
	var result strings.Builder

	addrs, err := net.InterfaceAddrs()
	if err == nil {
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					result.WriteString(fmt.Sprintf("%s\n", ipnet.IP.String()))
				}
			}
		}
	}

	if result.Len() == 0 {
		return "N/A"
	}
	return strings.TrimSpace(result.String())
}

func (s *windowsSystem) GetProcessCount(ctx context.Context) int {
	script := `(Get-Process).Count`
	out, err := runPS(ctx, script)
	if err == nil {
		count, _ := strconv.Atoi(strings.TrimSpace(out))
		return count
	}
	return 0
}

func (s *windowsSystem) GetUsers(ctx context.Context) string {
	script := `Get-WmiObject Win32_UserAccount | Where-Object LocalAccount -eq $true | ForEach-Object { $_.Name }`
	out, err := runPS(ctx, script)
	if err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	return "N/A"
}

func (s *windowsSystem) GetCPUInfo(ctx context.Context) string {
	var result strings.Builder
	script := `Get-WmiObject Win32_Processor | Select-Object -First 1 | ForEach-Object { "$($_.Name)|$($_.NumberOfCores)|$($_.NumberOfLogicalProcessors)|$($_.MaxClockSpeed)" }`

	out, err := runPS(ctx, script)
	if err == nil {
		parts := strings.Split(strings.TrimSpace(out), "|")
		if len(parts) >= 4 {
			result.WriteString(fmt.Sprintf("Модель: %s\n", parts[0]))
			result.WriteString(fmt.Sprintf("Ядра: %s\n", parts[1]))
			result.WriteString(fmt.Sprintf("Потоки: %s\n", parts[2]))
			result.WriteString(fmt.Sprintf("Частота: %s MHz", parts[3]))
			return result.String()
		}
	}

	return "N/A"
}
