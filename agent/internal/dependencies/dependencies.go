package dependencies

import (
	"Billy/agent/internal/config"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/logger"
	"Billy/domain/constants"
	"Billy/domain/controlChannel"
	"Billy/domain/devicesController"
	"Billy/domain/settings"
	"Billy/domain/storage"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Dependencies struct {
	Config            *config.Config
	StorageLogger     *logger.StorageWriter
	CloudStorage      storage.CloudStorage
	Settings          *settings.Settings
	ControlChannel    controlChannel.ControlChannel
	DevicesController *devicesController.DevicesController
}

func NewDependencies() (*Dependencies, error) {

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

	ControlChannel := Config.ControlChannelFactory(controlChannel.ControlChannelConfig{
		Token:    Config.ControlChannelToken,
		ProxyURL: Settings.Get().General.ProxyURL,
	})

	deps := &Dependencies{
		Config:         Config,
		CloudStorage:   CloudStorage,
		StorageLogger:  StorageLogger,
		Settings:       Settings,
		ControlChannel: ControlChannel,
	}

	outputs := []io.Writer{os.Stdout, deps.StorageLogger}
	if sink := logger.DebugSink(); sink != nil {
		outputs = append(outputs, sink)
	}

	logger.Init(logger.Config{
		Level:     slog.LevelDebug,
		AddSource: true,
		JSON:      false,
		Output:    io.MultiWriter(outputs...),
	})

	s := deps.Settings.Get()

	if err := i18n.Init(i18n.DefaultTag); err != nil {
		return nil, err
	}

	i18n.SetLanguage(s.General.Language)

	deps.DevicesController = devicesController.NewDevicesController()

	return deps, nil
}

func (d *Dependencies) Close() error {
	return d.StorageLogger.Close()
}
