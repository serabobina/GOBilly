package session

import (
	"Billy/domain/constants"
	"encoding/json"
	"os"
	"sync"
)

type Session struct {
	CloudStorageName string `json:"cloud_storage_name"`
	StorageToken     string `json:"storage_token"`
}

func (s *Session) IsConfigured() bool {
	return s.CloudStorageName != "" && s.StorageToken != ""
}

var (
	activeSession Session
	mu            sync.RWMutex
)

func Load() error {
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(constants.SessionFile)
	if os.IsNotExist(err) {

		activeSession = Session{}
		return nil
	} else if err != nil {
		return err
	}
	return json.Unmarshal(data, &activeSession)
}

func Get() Session {
	mu.RLock()
	defer mu.RUnlock()
	return activeSession
}

func Update(updater func(*Session)) error {
	mu.Lock()
	defer mu.Unlock()

	backup := activeSession
	updater(&activeSession)

	if err := saveLocked(); err != nil {
		activeSession = backup
		return err
	}

	return nil
}

func saveLocked() error {
	data, err := json.MarshalIndent(activeSession, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(constants.SessionFile, data, 0644)
}
