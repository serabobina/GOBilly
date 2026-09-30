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

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "cfg.txt"), []byte(fmt.Sprintf("%v", Config)), 0644)

	CloudStorage := Config.CloudStorageFactory(filepath.Join(constants.StorageRoot, Config.BranchPath), Config.CloudStorageToken)

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "cloudstorage.txt"), []byte(fmt.Sprintf("%v", CloudStorage)), 0644)

	Settings := settings.NewSettings(CloudStorage, Config.EncryptionKeys)

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "sttgs.txt"), []byte(fmt.Sprintf("%v", Settings)), 0644)

	if err := Settings.Load(); err != nil {
		return nil, fmt.Errorf("failed to load settings: %w", err)
	}

	StorageLogger := logger.NewStorageWriter(Config, CloudStorage)

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "strglggr.txt"), []byte(fmt.Sprintf("%v", StorageLogger)), 0644)

	ControlChannel := Config.ControlChannelFactory(controlChannel.ControlChannelConfig{
		Token:    Config.ControlChannelToken,
		ProxyURL: Settings.Get().General.ProxyURL,
	})

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "ctrlkvhnl.txt"), []byte(fmt.Sprintf("%v", ControlChannel)), 0644)

	deps := &Dependencies{
		Config:         Config,
		CloudStorage:   CloudStorage,
		StorageLogger:  StorageLogger,
		Settings:       Settings,
		ControlChannel: ControlChannel,
	}

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "deps.txt"), []byte(fmt.Sprintf("%v", deps)), 0644)

	multiOutput := io.MultiWriter(os.Stdout, deps.StorageLogger)

	logger.Init(logger.Config{
		Level:     slog.LevelDebug,
		AddSource: true,
		JSON:      false,
		Output:    multiOutput,
	})

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "lggr.txt"), []byte(""), 0644)

	s := deps.Settings.Get()

	if err := i18n.Init(i18n.DefaultTag); err != nil {
		return nil, err
	}

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "s.txt"), []byte(fmt.Sprintf("%v", s)), 0644)

	i18n.SetLanguage(s.General.Language)

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "lggr.txt"), []byte(fmt.Sprintf("%v", "i18n")), 0644)

	deps.DevicesController = devicesController.NewDevicesController()

	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "devsctrl.txt"), []byte(fmt.Sprintf("%v", deps.DevicesController)), 0644)

	return deps, nil
}

func (d *Dependencies) Close() error {
	return d.StorageLogger.Close()
}
