package config

import (
	"Billy/agent/internal/injected"
	"Billy/domain/controlChannel"
	"Billy/domain/encryption"
	"Billy/domain/errs"
	"Billy/domain/storage"
	"encoding/json"
	"fmt"
)

type Config struct {
	ControlChannelFactory controlChannel.ControlChannelFactory
	ControlChannelToken   string
	CloudStorageFactory   storage.StorageFactory
	CloudStorageToken     string
	BranchPath            string
	EncryptionKeys        encryption.EncryptionKeys
}

func Load() (*Config, error) {
	if injected.RawControlChannelToken == "" {
		return nil, errs.ErrConfigIsNotConfigured
	}

	var keys encryption.EncryptionKeys
	if err := json.Unmarshal([]byte(injected.RawEncryptionKeys), &keys); err != nil {
		return nil, err
	}

	CloudStorageName := injected.RawCloudStorageName

	var CloudStorageFactory storage.StorageFactory

	for _, s := range storage.AvailableStorages {
		if CloudStorageName == s.Name {
			CloudStorageFactory = s.Factory
			break
		}
	}

	if CloudStorageFactory == nil {
		return nil, fmt.Errorf("unknown cloud storage: %s", CloudStorageName)
	}

	ControlChannelName := injected.RawControlChannelName

	var ControlChannelFactory controlChannel.ControlChannelFactory

	for _, cc := range controlChannel.AvailableControlChannels {
		if ControlChannelName == cc.Name {
			ControlChannelFactory = cc.Factory
			break
		}
	}

	if ControlChannelFactory == nil {
		return nil, fmt.Errorf("unknown control channel: %s", ControlChannelName)
	}

	return &Config{
		ControlChannelFactory: ControlChannelFactory,
		ControlChannelToken:   injected.RawControlChannelToken,
		BranchPath:            injected.RawBranchPath,
		CloudStorageFactory:   CloudStorageFactory,
		CloudStorageToken:     injected.RawCloudStorageToken,
		EncryptionKeys:        keys,
	}, nil
}
