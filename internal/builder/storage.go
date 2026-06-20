package builder

import (
	"Billy/internal/config"
	"Billy/internal/storage"
	"os"
)

func initStorageStructure(storage storage.CloudStorage) error {

	exists, err := storage.Exists("branches")
	if err != nil {
		return err
	}
	if !exists {
		if err := storage.Mkdir("branches"); err != nil {
			return err
		}
	}

	exists, err = storage.Exists(config.MainConfigFile)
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

		if err := storage.Upload(tmpFile.Name(), config.MainConfigFile); err != nil {
			return err
		}
	}

	return nil
}

func SetCloudStorage(storageToken, storageName string) error {
	config.Update(func(s *config.Settings) {
		s.StorageToken = storageToken
		s.CloudStorageName = storageName
	})

	return nil
}
