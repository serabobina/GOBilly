package dependies

import (
	"Billy/agent/internal/config"
	"Billy/agent/internal/logger"
	"Billy/pkg/controlChannel"
	"Billy/pkg/settings"
	"Billy/pkg/storage"
)

type Dependies struct {
	Config         *config.Config
	StorageLogger  *logger.StorageWriter
	CloudStorage   storage.CloudStorage
	Settings       *settings.Settings
	ControlChannel controlChannel.ControlChannel
}
