package builder

import (
	"Billy/domain/constants"
	"Billy/domain/storage"
	"Billy/internal/session"
	"context"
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
		ctx := context.Background()
		if err := storage.Upload(ctx, tmpFile.Name(), constants.MainConfigFile); err != nil {
			return err
		}
	}

	return nil
}

func SetCloudStorage(storageToken, storageName string) error {
	// Surface the session-persist error: returning nil unconditionally would
	// let the app keep working with storage that silently reverts to the old
	// token after restart.
	return session.Update(func(s *session.Session) {
		s.StorageToken = storageToken
		s.CloudStorageName = storageName
	})
}
