package builder

import (
	"Billy/internal/config"
	"os"
)

func (a *App) initStorageStructure() error {

	exists, err := a.storage.Exists("branches")
	if err != nil {
		return err
	}
	if !exists {
		if err := a.storage.Mkdir("branches"); err != nil {
			return err
		}
	}

	exists, err = a.storage.Exists(config.MainConfigFile)
	if err != nil {
		return err
	}

	if !exists {
		tmpFile, err := os.CreateTemp("", "config-*.json")
		if err != nil {
			return err
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()

		if _, err := tmpFile.Write([]byte("{}")); err != nil {
			return err
		}

		if err := a.storage.Upload(tmpFile.Name(), config.MainConfigFile); err != nil {
			return err
		}
	}

	return nil
}
