package settings

import (
	"Billy/pkg/constants"
	"Billy/pkg/encryption"
	"Billy/pkg/storage"
	"encoding/json"
	"os"
	"sync"
)

var (
	activeSettings Settings
	mu             sync.RWMutex
)

type Settings struct {
	General GeneralSettings         `json:"general"`
	Users   map[string]UserSettings `json:"users"`
}

type GeneralSettings struct {
	Keylogger  int
	MainUserID string
}

type UserSettings struct {
	Language    string      `json:"language"`
	Permissions Permissions `json:"permissions"`
}

type Permissions struct {
	Allowed   []string `json:"allowed"`
	Forbidden []string `json:"forbidden"`
}

func Get() *Settings {
	return &activeSettings
}

func Load(s storage.CloudStorage, configPath string, encryptionKeys encryption.EncryptionKeys) error {
	mu.Lock()
	defer mu.Unlock()

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return err
	}

	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	if err := s.Download(configPath, tmpFile.Name()); err != nil {
		return err
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return err
	}

	settingsKey := encryptionKeys.SettingsKey
	salt := encryptionKeys.Salt

	decrypted, err := encryption.Decrypt(string(data), settingsKey, salt)
	if err != nil {
		return err
	}

	var raw Settings

	if err := json.Unmarshal([]byte(decrypted), &raw); err != nil {
		return err
	}

	activeSettings = raw

	return nil
}

func Save(s storage.CloudStorage, configPath string, encryptionKeys encryption.EncryptionKeys) error {
	mu.Lock()
	defer mu.Unlock()

	decrypted, err := json.Marshal(activeSettings)
	if err != nil {
		return err
	}

	settingsKey := encryptionKeys.SettingsKey
	salt := encryptionKeys.Salt

	encrypted, err := encryption.Encrypt(string(decrypted), settingsKey, salt)

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return err
	}

	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	if err := os.WriteFile(tmpFile.Name(), []byte(encrypted), 0644); err != nil {
		return err
	}

	if err := s.Upload(tmpFile.Name(), configPath+constants.BranchConfigFile); err != nil {
		return err
	}

	return nil
}
