//go:build windows

package virtualization

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type windowsVirtualization struct{}

func newVirtualization() Virtualization {
	return &windowsVirtualization{}
}

func (v *windowsVirtualization) Check() bool {
	checksPassed := 0

	hostname, err := os.Hostname()
	if err == nil {
		suspiciousNames := []string{
			"sandbox", "sand-box", "vm", "vbox", "virtual",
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

	if v.checkWMIManufacturer() {
		checksPassed++
	}

	if v.checkWMIBIOS() {
		checksPassed++
	}

	if !v.hasHypervisorCPUID() {
		checksPassed++
	}

	cpuCount := runtime.NumCPU()
	if cpuCount >= 2 {
		checksPassed++
	}

	if v.getTotalMemory() > 2*1024*1024*1024 {
		checksPassed++
	}

	if v.getUptimeMinutes() > 10 {
		checksPassed++
	}

	if !v.hasSandboxProcesses() {
		checksPassed++
	}

	return checksPassed >= 5
}

func (v *windowsVirtualization) checkWMIManufacturer() bool {
	cmd := exec.Command("wmic", "computersystem", "get", "manufacturer")
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	lowerOutput := strings.ToLower(string(output))
	suspiciousVendors := []string{
		"vmware", "virtualbox", "qemu", "xen", "kvm",
		"microsoft corporation", "innotek", "parallels",
	}

	for _, vendor := range suspiciousVendors {
		if strings.Contains(lowerOutput, vendor) {
			return false
		}
	}
	return true
}

func (v *windowsVirtualization) checkWMIBIOS() bool {
	cmd := exec.Command("wmic", "bios", "get", "serialnumber")
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Exact match against full dummy serials. Substring matching of "0"/"1"
	// would flag virtually every real serial (they contain digits).
	suspiciousSerials := []string{
		"vmware-", "virtualbox", "1234", "0000", "none", "not specified",
	}

	fields := strings.Fields(strings.TrimSpace(strings.ToLower(string(output))))
	serial := ""
	if len(fields) > 1 {
		// First field is the "SerialNumber" header.
		serial = fields[1]
	}

	for _, s := range suspiciousSerials {
		if serial == s {
			return false
		}
	}
	return true
}

func (v *windowsVirtualization) hasHypervisorCPUID() bool {
	cmd := exec.Command("wmic", "cpu", "get", "name")
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	lowerOutput := strings.ToLower(string(output))
	return strings.Contains(lowerOutput, "virtual") ||
		strings.Contains(lowerOutput, "vmware") ||
		strings.Contains(lowerOutput, "qemu")
}

func (v *windowsVirtualization) getTotalMemory() uint64 {
	type memoryStatusEx struct {
		Length               uint32
		MemoryLoad           uint32
		TotalPhys            uint64
		AvailPhys            uint64
		TotalPageFile        uint64
		AvailPageFile        uint64
		TotalVirtual         uint64
		AvailVirtual         uint64
		AvailExtendedVirtual uint64
	}

	kernel32 := windows.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx := kernel32.NewProc("GlobalMemoryStatusEx")

	var memStat memoryStatusEx
	memStat.Length = uint32(unsafe.Sizeof(memStat))

	procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memStat)))
	return memStat.TotalPhys
}

func (v *windowsVirtualization) getUptimeMinutes() uint64 {
	kernel32 := windows.NewLazyDLL("kernel32.dll")
	procGetTickCount64 := kernel32.NewProc("GetTickCount64")

	ret, _, _ := procGetTickCount64.Call()
	return uint64(ret) / 1000 / 60
}

func (v *windowsVirtualization) hasSandboxProcesses() bool {
	sandboxProcesses := []string{
		"vboxservice", "vboxtray", "vmwaretray", "vmwareuser",
		"xenservice", "xenagent", "vmtoolsd", "vmsrvc",
		"wireshark", "procmon", "processhacker", "autoruns",
		"fiddler", "charles", "ida", "ollydbg", "x64dbg",
		"windbg", "dnspy", "ilspy",
	}

	cmd := exec.Command("tasklist")
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	lowerOutput := strings.ToLower(string(output))
	for _, proc := range sandboxProcesses {
		if strings.Contains(lowerOutput, strings.ToLower(proc)) {
			return true
		}
	}
	return false
}
