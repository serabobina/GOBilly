package settings

import (
	"Billy/domain/constants"
	"Billy/domain/encryption"
	"Billy/domain/storage"
	"context"
	"encoding/json"
	"os"
	"sync"
)

type Settings struct {
	activeSettings *SettingsRoot
	storage        storage.CloudStorage
	mu             sync.RWMutex
	encryptionKeys encryption.EncryptionKeys
}

type SettingsRoot struct {
	General GeneralSettings         `json:"general"`
	Users   map[string]UserSettings `json:"users"`
}

type GeneralSettings struct {
	Language   string `json:"language"`
	Keylogger  int    `json:"keylogger"`
	MainUserID string `json:"main_user_id"`
	ProxyURL   string `json:"proxy_url"`
}

type UserSettings struct {
	Permissions Permissions `json:"permissions"`
}

type Permissions struct {
	Allowed   []string `json:"allowed"`
	Forbidden []string `json:"forbidden"`
}

func NewSettings(s storage.CloudStorage, e encryption.EncryptionKeys) *Settings {
	return &Settings{
		activeSettings: &SettingsRoot{
			Users: make(map[string]UserSettings),
		},
		storage:        s,
		encryptionKeys: e,
	}
}

func (s *Settings) Get() SettingsRoot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var copyRoot SettingsRoot

	data, _ := json.Marshal(s.activeSettings)
	json.Unmarshal(data, &copyRoot)

	return copyRoot
}

func (s *Settings) Update(updater func(s *SettingsRoot)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	updater(s.activeSettings)

	return s.saveLocked()
}

func (s *Settings) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	ctx := context.Background()
	if err := s.storage.Download(ctx, constants.BranchConfigFile, tmpFile.Name()); err != nil {
		return err
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return err
	}

	decrypted, err := encryption.Decrypt(string(data), s.encryptionKeys.SettingsKey, s.encryptionKeys.Salt)
	if err != nil {
		return err
	}

	var raw *SettingsRoot
	if err := json.Unmarshal([]byte(decrypted), &raw); err != nil {
		return err
	}

	if raw.Users == nil {
		raw.Users = make(map[string]UserSettings)
	}

	s.activeSettings = raw
	return nil
}

func (s *Settings) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.saveLocked()
}

func (s *Settings) saveLocked() error {
	decrypted, err := json.Marshal(s.activeSettings)
	if err != nil {
		return err
	}

	encrypted, err := encryption.Encrypt(string(decrypted), s.encryptionKeys.SettingsKey, s.encryptionKeys.Salt)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	if err := os.WriteFile(tmpFile.Name(), []byte(encrypted), 0644); err != nil {
		return err
	}

	ctx := context.Background()
	if err := s.storage.Upload(ctx, tmpFile.Name(), constants.BranchConfigFile); err != nil {
		return err
	}

	return nil
}
