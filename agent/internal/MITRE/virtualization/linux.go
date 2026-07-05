//go:build linux
// +build linux

package virtualization

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type linuxVirtualization struct{}

func newVirtualization() Virtualization {
	return &linuxVirtualization{}
}

func (v *linuxVirtualization) Check() bool {
	checksPassed := 0

	// Checking 1: Host name check
	hostname, err := os.Hostname()
	if err == nil {
		suspiciousNames := []string{
			"sandbox", "sand-box", "vm", "vbox", "virtual", "kali",
			"malware", "cuckoo", "analysis", "analyze", "virus", "test",
			"malware-analysis",
		}
		isSuspicious := false
		lowerHostname := strings.ToLower(hostname)
		for _, name := range suspiciousNames {
			if strings.Contains(lowerHostname, name) {
				isSuspicious = true
				break
			}
		}
		if !isSuspicious {
			checksPassed++
		}
	}

	// Checking 2: systemd-detect-virt
	cmd := exec.Command("systemd-detect-virt")
	output, err := cmd.Output()
	if err == nil && strings.TrimSpace(string(output)) == "none" {
		checksPassed++
	}

	// Checking 3: /proc/cpuinfo for gipervisor
	cpuInfo, err := os.ReadFile("/proc/cpuinfo")
	if err == nil {
		lowerCPU := strings.ToLower(string(cpuInfo))
		if !strings.Contains(lowerCPU, "hypervisor") &&
			!strings.Contains(lowerCPU, "vmware") &&
			!strings.Contains(lowerCPU, "virtualbox") &&
			!strings.Contains(lowerCPU, "qemu") &&
			!strings.Contains(lowerCPU, "kvm") {
			checksPassed++
		}
	}

	// Checking 4: Uptime системы
	uptimeData, err := os.ReadFile("/proc/uptime")
	if err == nil {
		fields := strings.Fields(string(uptimeData))
		if len(fields) > 0 {
			var uptime float64
			fmt.Sscanf(fields[0], "%f", &uptime)
			if uptime > 900 { // more than 15 mins
				checksPassed++
			}
		}
	}

	// Checking 5: Count of CPU (sandboxes have 1-2 cores)
	cpuCount := runtime.NumCPU()
	if cpuCount >= 2 {
		checksPassed++
	}

	// Checking 6: RAM (< 2GB — suspiciously)
	memInfo, err := os.ReadFile("/proc/meminfo")
	if err == nil {
		memStr := string(memInfo)
		if strings.Contains(memStr, "MemTotal:") {
			lines := strings.Split(memStr, "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						var memKB int64
						fmt.Sscanf(fields[1], "%d", &memKB)
						if memKB > 2000000 { // > 2GB
							checksPassed++
						}
					}
					break
				}
			}
		}
	}

	// Checking 7: Debugger
	debugEnv := []string{"LD_PRELOAD", "LD_DEBUG", "LD_AUDIT", "LD_LIBRARY_PATH"}
	envClean := true
	for _, env := range debugEnv {
		if os.Getenv(env) != "" {
			envClean = false
			break
		}
	}
	if envClean {
		checksPassed++
	}

	return checksPassed >= 5
}
