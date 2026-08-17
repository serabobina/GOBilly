package builder

import (
	"Billy/domain/constants"
	"Billy/domain/storage"
	"Billy/internal/session"
	"os"
)

func InitStorageStructure(storage storage.CloudStorage) error {

	exists, err := storage.Exists("branches")
	if err != nil {
		return err
	}
	if !exists {
		if err := storage.Mkdir("branches"); err != nil {
			return err
		}
	}

	exists, err = storage.Exists(constants.MainConfigFile)
	if err != nil {
		return err
	}

	if !exists {
		tmpFile, err := os.CreateTemp("", "config-*.json")
		if err != nil {
			return err
		}
		defer os.Remove(tmpFile.Name())

		if _, err := tmpFile.Write([]byte("{}")); err != nil {
			return err
		}

		tmpFile.Close()

		if err := storage.Upload(tmpFile.Name(), constants.MainConfigFile); err != nil {
			return err
		}
	}

	return nil
}

func SetCloudStorage(storageToken, storageName string) error {
	session.Update(func(s *session.Session) {
		s.StorageToken = storageToken
		s.CloudStorageName = storageName
	})

	return nil
}
