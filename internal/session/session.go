package session

import (
	"Billy/pkg/constants"
	"Billy/pkg/storage"
	"encoding/json"
	"os"
	"sync"
)

type Session struct {
	CloudStorageName string
	StorageToken     string
}

var (
	activeSession Session
	mu            sync.Mutex
)

func Load() error {
	data, err := os.ReadFile(constants.SessionFile)
	if os.IsNotExist(err) {
		activeSession = Session{CloudStorageName: storage.LocalStorageInfo.Name, StorageToken: ""}
		return save()
	} else if err != nil {
		return err
	}
	return json.Unmarshal(data, &activeSession)
}

func Get() Session {
	mu.Lock()
	defer mu.Unlock()
	return activeSession
}

func Update(updater func(*Session)) error {
	mu.Lock()
	defer mu.Unlock()

	backup := activeSession

	updater(&activeSession)
	err := save()
	if err != nil {
		activeSession = backup
		return err
	}

	return nil
}

func save() error {
	data, err := json.MarshalIndent(activeSession, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(constants.SessionFile, data, 0644)
}
