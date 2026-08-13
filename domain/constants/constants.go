package constants

import (
	"os"
	"path/filepath"
	"runtime"
)

func getHomeDir() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("USERPROFILE")
	}
	return os.Getenv("HOME")
}

func getAppDataDir() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("APPDATA")
	}
	return os.Getenv("HOME")
}

func getLocalAppDataDir() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("LOCALAPPDATA")
	}
	return os.Getenv("HOME")
}

func getCacheDir() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("LOCALAPPDATA")
	}

	if cacheDir := os.Getenv("XDG_CACHE_HOME"); cacheDir != "" {
		return cacheDir
	}
	return filepath.Join(os.Getenv("HOME"), ".cache")
}

var (
	HomeDir      = getHomeDir()
	AppdataDir   = getAppDataDir()
	LocalAppData = getLocalAppDataDir()
	CacheDir     = getCacheDir()

	StorageRoot = "billy_storage/"
	BranchesDir = "branches/"

	MainConfigFile   = "config.json"
	BranchConfigFile = "config.json"
	BinDir           = "bin/"
	LogsDir          = "logs/"
	SessionFile      = ".session"
	AgentDir         = "agent/"

	EnctyptionKeysFile = "encryption_keys.json"
	AgentMainFile      = AgentDir + "cmd/main.go"
	AgentInjectedPath  = "Billy/agent/internal/injected"

	AgentFileNameWindows = "Billy.exe"
	AgentFileNameLinux   = "Billy"

	PersistenceDir_Linux  = filepath.Join(getHomeDir(), ".cache", ".dbus")
	PersistenceName_Linux = "dbus-daemon"
	HiddenPath_Linux      = filepath.Join(PersistenceDir_Linux, "."+PersistenceName_Linux)

	PersistenceDir_Windows  = filepath.Join(getAppDataDir(), "Microsoft", "Windows", "Caches")
	PersistenceName_Windows = "WindowsSecurityHealth.exe"
	HiddenPath_Windows      = filepath.Join(PersistenceDir_Windows, PersistenceName_Windows)

	FFmpegDir_Linux  = filepath.Join(CacheDir, "ffmpeg")
	FFmpegName_Linux = "ffmpeg"
	FFmpegPath_Linux = filepath.Join(FFmpegDir_Linux, FFmpegName_Linux)
	FFmpegURL_Linux  = "https://github.com/eugeneware/ffmpeg-static/releases/latest/download/ffmpeg-linux-x64"

	FFmpegDir_Windows  = filepath.Join(LocalAppData, "ffmpeg")
	FFmpegName_Windows = "ffmpeg.exe"
	FFmpegPath_Windows = filepath.Join(FFmpegDir_Windows, FFmpegName_Windows)
	FFmpegURL_Windows  = "https://github.com/eugeneware/ffmpeg-static/releases/latest/download/ffmpeg-win32-x64"
)
