package config

import (
	"Billy/internal/storage"
	"encoding/json"
	"os"
	"sync"
)

type Settings struct {
	CloudStorageName string
	StorageToken     string
}

var (
	activeSettings Settings
	mu             sync.Mutex
)

func Load() error {
	data, err := os.ReadFile(SettingsFile)
	if os.IsNotExist(err) {
		activeSettings = Settings{CloudStorageName: storage.LocalStorageInfo.Name, StorageToken: ""}
		return save()
	} else if err != nil {
		return err
	}
	return json.Unmarshal(data, &activeSettings)
}

func Get() Settings {
	mu.Lock()
	defer mu.Unlock()
	return activeSettings
}

func Update(updater func(*Settings)) error {
	mu.Lock()
	defer mu.Unlock()

	backup := activeSettings

	updater(&activeSettings)
	err := save()
	if err != nil {
		activeSettings = backup
		return err
	}

	return nil
}

func save() error {
	data, err := json.MarshalIndent(activeSettings, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(SettingsFile, data, 0644)
}
