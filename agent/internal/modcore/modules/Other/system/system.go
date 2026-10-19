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
	"runtime"
	"strings"
	"sync"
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
		Text:        i18n.Tf("System_module.GetSystemInfo_function.Message", getSystemInfoData(ctx, deps)),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func getSystemInfoData(ctx context.Context, deps *dependencies.Dependencies) map[string]string {
	data := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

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
	data["CurrentPID"] = fmt.Sprintf("%d", os.Getpid())
	data["PPID"] = fmt.Sprintf("%d", os.Getppid())
	data["Path"] = getEnvVar("PATH", "N/A")
	data["Lang"] = getEnvVar("LANG", "N/A")
	data["Term"] = getEnvVar("TERM", "N/A")
	data["Shell"] = getEnvVar("SHELL", getEnvVar("COMSPEC", "N/A"))

	tasks := []func(){
		func() {
			uptime := deps.DevicesController.System.GetUptime(ctx)
			bootTime := "N/A"
			uptimeStr := "N/A"
			if uptime > 0 {
				days := uptime / 86400
				hours := (uptime % 86400) / 3600
				minutes := (uptime % 3600) / 60
				seconds := uptime % 60
				bootTime = time.Now().Add(-time.Duration(uptime) * time.Second).Format("2006-01-02 15:04:05")
				uptimeStr = fmt.Sprintf("%d days, %02d:%02d:%02d", days, hours, minutes, seconds)
			}
			mu.Lock()
			data["Uptime"] = uptimeStr
			data["BootTime"] = bootTime
			mu.Unlock()
		},
		func() {
			total, free, used, percent := deps.DevicesController.System.GetMemoryInfo(ctx)
			mu.Lock()
			data["MemTotal"] = total
			data["MemFree"] = free
			data["MemUsed"] = used
			data["MemPercent"] = percent
			mu.Unlock()
		},
		func() {
			diskInfo := deps.DevicesController.System.GetDiskInfo(ctx)
			mu.Lock()
			data["DiskInfo"] = diskInfo
			mu.Unlock()
		},
		func() {
			netInfo := deps.DevicesController.System.GetNetworkInfo(ctx)
			mu.Lock()
			data["NetworkInfo"] = netInfo
			mu.Unlock()
		},
		func() {
			procCount := fmt.Sprintf("%d", deps.DevicesController.System.GetProcessCount(ctx))
			mu.Lock()
			data["ProcessCount"] = procCount
			mu.Unlock()
		},
		func() {
			users := deps.DevicesController.System.GetUsers(ctx)
			mu.Lock()
			data["Users"] = users
			mu.Unlock()
		},
		func() {
			cpu := deps.DevicesController.System.GetCPUInfo(ctx)
			mu.Lock()
			data["CPUInfo"] = cpu
			mu.Unlock()
		},
	}

	for _, task := range tasks {
		wg.Add(1)
		go func(t func()) {
			defer wg.Done()
			t()
		}(task)
	}

	wg.Wait()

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

func shell_function_callback_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	if err := deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.T("System_module.Shell_function.Started"),
		ReplyMarkup: &controlChannel.ReplyMarkup{
			Buttons: []controlChannel.Button{
				utils.GetCancelTextCaptureButton(),
			},
		},
	}); err != nil {
		return err
	}

	h.Registry.StartTextCapture(cd.ChatID, cd.FromUser, func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, td controlChannel.TextData) error {
		return shell_commands_handlerfunc(ctx, h, deps, td)
	}, false)

	return nil
}

func shell_commands_handlerfunc(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, td controlChannel.TextData) error {
	res, err := deps.DevicesController.Shell.Execute(ctx, td.Text, true, false)

	text := res
	if err != nil {
		text = fmt.Sprintf("%s: %s", err.Error(), res)
	}

	if strings.TrimSpace(text) != "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      td.ChatID,
			Text:        text,
			WithoutHTML: true,
		})
	}
	return nil
}
