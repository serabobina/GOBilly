package system

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "system",
		Preview:     "System_module.Preview",
		Description: "System_module.Description",
	}

	getSystemInfoFunc := &handler.CallbackFunction{
		Name:    "getsysteminfo",
		Preview: "System_module.GetSystemInfo_function.Preview",
		Handler: getSystemInfo_function_callback_handler,
	}
	shellFunc := &handler.CallbackFunction{
		Name:    "shell",
		Preview: "System_module.Shell_function.Preview",
		Handler: shell_function_callback_handler,
	}
	m.AddCallbackFunction(getSystemInfoFunc)
	m.AddCallbackFunction(shellFunc)
	return m
}

func getSystemInfo_function_callback_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.Tf("System_module.GetSystemInfo_function.Message", getSystemInfoData()),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	},
	)
}

func getSystemInfoData() map[string]string {
	data := make(map[string]string)

	data["OS"] = runtime.GOOS
	data["Arch"] = runtime.GOARCH
	data["CpuCores"] = fmt.Sprintf("%d", runtime.NumCPU())
	data["GoVersion"] = runtime.Version()
	data["Compiler"] = runtime.Compiler

	hostname, _ := os.Hostname()
	data["Hostname"] = hostname
	data["Username"] = getUsername()
	data["HomeDir"] = getHomeDir()
	data["WorkingDir"] = getWorkingDir()
	data["TempDir"] = os.TempDir()

	uptime := getUptime()
	if uptime > 0 {
		days := uptime / 86400
		hours := (uptime % 86400) / 3600
		minutes := (uptime % 3600) / 60
		seconds := uptime % 60
		data["Uptime"] = fmt.Sprintf("%d days, %02d:%02d:%02d", days, hours, minutes, seconds)
		data["BootTime"] = getBootTime()
	} else {
		data["Uptime"] = "N/A"
		data["BootTime"] = "N/A"
	}

	memTotal, memFree, memUsed, memPercent := getMemoryInfo()
	data["MemTotal"] = fmt.Sprintf("%.2f GB", float64(memTotal)/1024/1024/1024)
	data["MemUsed"] = fmt.Sprintf("%.2f GB", float64(memUsed)/1024/1024/1024)
	data["MemFree"] = fmt.Sprintf("%.2f GB", float64(memFree)/1024/1024/1024)
	data["MemPercent"] = fmt.Sprintf("%.1f%%", memPercent)

	data["DiskInfo"] = getDiskInfo()

	data["NetworkInfo"] = getNetworkInfo()

	data["ProcessCount"] = fmt.Sprintf("%d", getProcessCount())
	data["CurrentPID"] = fmt.Sprintf("%d", os.Getpid())
	data["PPID"] = fmt.Sprintf("%d", os.Getppid())

	data["Users"] = getUsers()

	data["Path"] = getEnvVar("PATH", "N/A")
	data["Lang"] = getEnvVar("LANG", "N/A")
	data["Term"] = getEnvVar("TERM", "N/A")
	data["Shell"] = getEnvVar("SHELL", getEnvVar("COMSPEC", "N/A"))

	data["CPUInfo"] = getCPUInfo()

	return data
}

func getUsername() string {
	for _, env := range []string{"USER", "USERNAME", "LOGNAME"} {
		if val := os.Getenv(env); val != "" {
			return val
		}
	}
	return "unknown"
}

func getHomeDir() string {
	for _, env := range []string{"HOME", "USERPROFILE"} {
		if val := os.Getenv(env); val != "" {
			return val
		}
	}
	return os.TempDir()
}

func getWorkingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return dir
}

func getEnvVar(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

func getUptime() int64 {
	if runtime.GOOS == "windows" {
		return getUptimeWindows()
	}
	return getUptimeUnix()
}

func getUptimeUnix() int64 {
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

func getUptimeWindows() int64 {
	out, err := exec.Command("wmic", "os", "get", "lastbootuptime").Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ".") && !strings.HasPrefix(line, "LastBootUpTime") {
			if len(line) >= 14 {
				year, _ := strconv.Atoi(line[0:4])
				month, _ := strconv.Atoi(line[4:6])
				day, _ := strconv.Atoi(line[6:8])
				hour, _ := strconv.Atoi(line[8:10])
				min, _ := strconv.Atoi(line[10:12])
				sec, _ := strconv.Atoi(line[12:14])

				bootTime := time.Date(year, time.Month(month), day, hour, min, sec, 0, time.Local)
				return int64(time.Since(bootTime).Seconds())
			}
		}
	}
	return 0
}

func getBootTime() string {
	uptime := getUptime()
	if uptime == 0 {
		return "N/A"
	}
	bootTime := time.Now().Add(-time.Duration(uptime) * time.Second)
	return bootTime.Format("2006-01-02 15:04:05")
}

func getMemoryInfo() (total, free, used uint64, percent float64) {
	if runtime.GOOS == "windows" {
		return getMemoryWindows()
	}
	return getMemoryUnix()
}

func getMemoryUnix() (total, free, used uint64, percent float64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, 0
	}

	lines := strings.Split(string(data), "\n")
	var memTotal, memAvailable uint64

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
	return
}

func getMemoryWindows() (total, free, used uint64, percent float64) {
	out, err := exec.Command("wmic", "os", "get", "TotalVisibleMemorySize,FreePhysicalMemory").Output()
	if err != nil {
		return 0, 0, 0, 0
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			totalKB, _ := strconv.ParseUint(fields[0], 10, 64)
			freeKB, _ := strconv.ParseUint(fields[1], 10, 64)
			if totalKB > 0 {
				total = totalKB * 1024
				free = freeKB * 1024
				used = total - free
				percent = float64(used) / float64(total) * 100
				return
			}
		}
	}
	return
}

func getDiskInfo() string {
	if runtime.GOOS == "windows" {
		return getDiskInfoWindows()
	}
	return getDiskInfoUnix()
}

func getDiskInfoUnix() string {
	var result strings.Builder

	cmd := exec.Command("df", "-h")
	out, err := cmd.Output()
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
		result.WriteString("N/A\n")
	}
	return result.String()
}

func getDiskInfoWindows() string {
	var result strings.Builder

	out, err := exec.Command("wmic", "logicaldisk", "get", "DeviceID,Size,FreeSpace").Output()
	if err != nil {
		return "N/A\n"
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			device := fields[0]
			size, _ := strconv.ParseUint(fields[1], 10, 64)
			free, _ := strconv.ParseUint(fields[2], 10, 64)
			if size > 0 {
				used := size - free
				percent := float64(used) / float64(size) * 100
				result.WriteString(fmt.Sprintf("%-10s %6.1fGB / %-6.1fGB (%.1f%% used)\n",
					device, float64(used)/1024/1024/1024, float64(size)/1024/1024/1024, percent))
			}
		}
	}

	if result.Len() == 0 {
		result.WriteString("N/A\n")
	}
	return result.String()
}

func getNetworkInfo() string {
	var result strings.Builder

	if runtime.GOOS == "windows" {
		out, err := exec.Command("ipconfig").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, "IPv4") || strings.Contains(line, "IP Address") {
					parts := strings.Split(line, ":")
					if len(parts) >= 2 {
						ip := strings.TrimSpace(parts[1])
						if ip != "" && !strings.Contains(ip, "127.0.0.1") && !strings.Contains(ip, "::1") {
							result.WriteString(fmt.Sprintf("%s\n", ip))
						}
					}
				}
			}
		}
	} else {
		cmd := exec.Command("ip", "-4", "addr", "show")
		out, err := cmd.Output()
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
	}

	if result.Len() == 0 {
		result.WriteString("N/A\n")
	}
	return result.String()
}

func getProcessCount() int {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist").Output()
		if err != nil {
			return 0
		}
		lines := strings.Split(string(out), "\n")
		return len(lines) - 4
	}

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

func getUsers() string {
	var result strings.Builder

	if runtime.GOOS == "windows" {
		out, err := exec.Command("wmic", "useraccount", "get", "name").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line != "" && line != "Name" {
					result.WriteString(fmt.Sprintf("%s\n", line))
				}
			}
		}
	} else {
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
	}

	if result.Len() == 0 {
		result.WriteString("N/A\n")
	}
	return result.String()
}

func getCPUInfo() string {
	var result strings.Builder

	if runtime.GOOS == "windows" {
		out, err := exec.Command("wmic", "cpu", "get", "name,numberofcores,numberoflogicalprocessors,maxclockspeed").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for i, line := range lines {
				if i == 0 {
					continue
				}
				line = strings.TrimSpace(line)
				if line != "" {
					fields := strings.Fields(line)
					if len(fields) >= 4 {
						result.WriteString(fmt.Sprintf("Model: %s\n", strings.Join(fields[:len(fields)-3], " ")))
						result.WriteString(fmt.Sprintf("Cores: %s\n", fields[len(fields)-3]))
						result.WriteString(fmt.Sprintf("Logical: %s\n", fields[len(fields)-2]))
						result.WriteString(fmt.Sprintf("Max Speed: %s MHz\n", fields[len(fields)-1]))
					}
				}
			}
		}
	} else {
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
	}

	if result.Len() == 0 {
		result.WriteString("N/A\n")
	}
	return result.String()
}

func shell_function_callback_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	if err := deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("System_module.Shell_function.Message"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	}); err != nil {
		return err
	}
	return utils.Start_capturing(h, deps, cd.ChatID, i18n.T(cf.Preview), shell_commands_handlerfunc)
}

func shell_commands_handlerfunc(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, td controlChannel.TextData) error {
	res, err := deps.DevicesController.Shell.Execute(ctx, td.Text)

	text := res
	if err != nil {
		text = fmt.Sprintf("%s: %s", err.Error(), res)
	}
	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID:      td.ChatID,
		Text:        text,
		WithoutHTML: true,
	})
}
