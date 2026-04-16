package settings

import (
	"Billy/internal/config"
	"Billy/internal/storage"
	"encoding/json"
	"os"
)

type Settings struct {
	CloudStorageName string
	StorageToken     string
}

var defaultSettings = &Settings{storage.LocalStorageInfo.Name, ""}

func Get() (*Settings, error) {
	data, err := os.ReadFile(config.SettingsFile)
	if err != nil {
		return defaultSettings, nil
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return defaultSettings, nil
	}
	return &settings, nil
}

func Save(s *Settings) error {
	data, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(config.SettingsFile, data, 0600)
}
