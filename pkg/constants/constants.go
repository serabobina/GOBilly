package constants

import (
	"os"
	"path/filepath"
)

var (
	StorageRoot          = filepath.Join(os.Getenv("HOME"), ".billy_storage/")
	BranchesDir          = "branches/"
	MainConfigFile       = "config.json"
	BranchConfigFile     = "config.json"
	BinDir               = "bin/"
	LogsDir              = "logs/"
	LogFile              = "log.txt"
	SessionFile          = ".session"
	AgentDir             = "agent/"
	EnctyptionKeysFile   = "encryption_keys.json"
	AgentMainFile        = AgentDir + "cmd/main.go"
	AgentInjectedPath    = "Billy/agent/internal/injected"
	AgentFileNameWindows = "Billy.exe"
	AgentFileNameLinux   = "Billy"

	PersistenceDir_Linux  = filepath.Join(os.Getenv("HOME"), ".cache", ".dbus")
	PersistenceName_Linux = "dbus-daemon"
	HiddenPath_Linux      = filepath.Join(PersistenceDir_Linux, "."+PersistenceName_Linux)

	PersistenceDir_Windows  = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Caches")
	PersistenceName_Windows = "WindowsSecurityHealth.exe"
	HiddenPath_Windows      = filepath.Join(PersistenceDir_Windows, PersistenceName_Windows)
)
