package dependies

import (
	"Billy/agent/internal/config"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/logger"
	"Billy/domain/constants"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"Billy/domain/storage"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Dependies struct {
	Config         *config.Config
	StorageLogger  *logger.StorageWriter
	CloudStorage   storage.CloudStorage
	Settings       *settings.Settings
	ControlChannel controlChannel.ControlChannel
}

func NewDependies() (*Dependies, error) {
	Config, err := config.Load()
	if err != nil {
		return nil, err
	}

	CloudStorage := Config.CloudStorageFactory(filepath.Join(constants.StorageRoot, Config.BranchPath), Config.CloudStorageToken)

	Settings := settings.NewSettings(CloudStorage, Config.EncryptionKeys)

	if err := Settings.Load(); err != nil {
		return nil, fmt.Errorf("failed to load settings: %w", err)
	}

	StorageLogger := logger.NewStorageWriter(Config, CloudStorage)

	ControlChannel := Config.ControlChannelFactory(Config.ControlChannelToken)

	deps := &Dependies{
		Config:         Config,
		CloudStorage:   CloudStorage,
		StorageLogger:  StorageLogger,
		Settings:       Settings,
		ControlChannel: ControlChannel,
	}

	multiOutput := io.MultiWriter(os.Stdout, deps.StorageLogger)

	logger.Init(logger.Config{
		Level:     slog.LevelDebug,
		AddSource: true,
		JSON:      false,
		Output:    multiOutput,
	})

	s := deps.Settings.Get()

	if err := i18n.Init(i18n.DefaultTag); err != nil {
		return nil, err
	}

	i18n.SetLanguage(s.General.Language)

	return deps, nil
}

func (d *Dependies) Close() error {
	return d.StorageLogger.Close()
}
