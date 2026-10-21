//go:build windows

package persistence

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	coinitApartmentThreaded = 0x2
	clsctxInprocServer      = 0x1
	swShowMinNoActive       = 7
)

var (
	ole32                = windows.NewLazySystemDLL("ole32.dll")
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	clsidShellLink = windows.GUID{
		Data1: 0x00021401,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIShellLinkW = windows.GUID{
		Data1: 0x000214F9,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIPersistFile = windows.GUID{
		Data1: 0x0000010B,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
)

type iShellLinkWVtbl struct {
	queryInterface  uintptr
	addRef          uintptr
	release         uintptr
	getPath         uintptr
	getIDList       uintptr
	setIDList       uintptr
	getDescription  uintptr
	setDescription  uintptr
	getWorkDir      uintptr
	setWorkDir      uintptr
	getArguments    uintptr
	setArguments    uintptr
	getHotkey       uintptr
	setHotkey       uintptr
	getShowCmd      uintptr
	setShowCmd      uintptr
	getIconLocation uintptr
	setIconLocation uintptr
	setRelativePath uintptr
	resolve         uintptr
	setPath         uintptr
}

type iShellLinkW struct {
	rawVTable *iShellLinkWVtbl
}

type iPersistFileVtbl struct {
	queryInterface uintptr
	addRef         uintptr
	release        uintptr
	getClassID     uintptr
	isDirty        uintptr
	load           uintptr
	save           uintptr
	saveCompleted  uintptr
	getCurFile     uintptr
}

type iPersistFile struct {
	rawVTable *iPersistFileVtbl
}

func hresultFailed(hr uintptr) bool {
	return int32(hr) < 0
}

// writeShortcut creates a Windows Shell Link (.lnk) in-process through the
// IShellLinkW/IPersistFile COM interfaces. Unlike the previous VBS variant it
// never spawns cscript.exe, cmd.exe or any other child process.
func writeShortcut(lnkPath, targetPath, workingDir, description string) error {
	// All COM apartment calls must stay on a single OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// RPC_E_CHANGED_MODE (already initialized in another apartment mode) is
	// benign for CoCreateInstance, so a failed CoInitializeEx is tolerated.
	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	if !hresultFailed(hr) {
		defer procCoUninitialize.Call()
	}

	var link *iShellLinkW
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIShellLinkW)),
		uintptr(unsafe.Pointer(&link)),
	)
	if hresultFailed(hr) || link == nil {
		return fmt.Errorf("CoCreateInstance(IShellLinkW) failed: 0x%08X", uint32(hr))
	}

	linkVtable := link.rawVTable
	defer func() {
		if link != nil {
			syscall.SyscallN(linkVtable.release, uintptr(unsafe.Pointer(link)))
		}
	}()

	targetPtr, err := windows.UTF16PtrFromString(targetPath)
	if err != nil {
		return fmt.Errorf("target path: %w", err)
	}
	if hr, _, _ := syscall.SyscallN(linkVtable.setPath,
		uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(targetPtr))); hresultFailed(hr) {
		return fmt.Errorf("IShellLinkW::SetPath failed: 0x%08X", uint32(hr))
	}

	workingDirPtr, err := windows.UTF16PtrFromString(workingDir)
	if err != nil {
		return fmt.Errorf("working dir: %w", err)
	}
	if hr, _, _ := syscall.SyscallN(linkVtable.setWorkDir,
		uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(workingDirPtr))); hresultFailed(hr) {
		return fmt.Errorf("IShellLinkW::SetWorkingDirectory failed: 0x%08X", uint32(hr))
	}

	descriptionPtr, err := windows.UTF16PtrFromString(description)
	if err != nil {
		return fmt.Errorf("description: %w", err)
	}
	if hr, _, _ := syscall.SyscallN(linkVtable.setDescription,
		uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(descriptionPtr))); hresultFailed(hr) {
		return fmt.Errorf("IShellLinkW::SetDescription failed: 0x%08X", uint32(hr))
	}

	if hr, _, _ := syscall.SyscallN(linkVtable.setShowCmd,
		uintptr(unsafe.Pointer(link)), swShowMinNoActive); hresultFailed(hr) {
		return fmt.Errorf("IShellLinkW::SetShowCmd failed: 0x%08X", uint32(hr))
	}

	var persist *iPersistFile
	if hr, _, _ := syscall.SyscallN(linkVtable.queryInterface,
		uintptr(unsafe.Pointer(link)),
		uintptr(unsafe.Pointer(&iidIPersistFile)),
		uintptr(unsafe.Pointer(&persist)),
	); hresultFailed(hr) || persist == nil {
		return fmt.Errorf("IShellLinkW::QueryInterface(IPersistFile) failed: 0x%08X", uint32(hr))
	}

	persistVtable := persist.rawVTable
	defer func() {
		if persist != nil {
			syscall.SyscallN(persistVtable.release, uintptr(unsafe.Pointer(persist)))
		}
	}()

	lnkPtr, err := windows.UTF16PtrFromString(lnkPath)
	if err != nil {
		return fmt.Errorf("lnk path: %w", err)
	}
	if hr, _, _ := syscall.SyscallN(persistVtable.save,
		uintptr(unsafe.Pointer(persist)),
		uintptr(unsafe.Pointer(lnkPtr)),
		1, // fRemember: persist the shortcut under lnkPath
	); hresultFailed(hr) {
		return fmt.Errorf("IPersistFile::Save failed: 0x%08X", uint32(hr))
	}

	return nil
}
