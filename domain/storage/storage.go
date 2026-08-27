package storage

import (
	"Billy/domain/errs"
	"context"
)

type CloudStorage interface {
	GetToken() string
	CheckTokenValid() error
	Exists(path string) (bool, error)
	IsFile(path string) (bool, error)
	IsDir(path string) (bool, error)
	Upload(ctx context.Context, localPath, remotePath string) error
	Download(ctx context.Context, remotePath, localPath string) error
	Delete(path string, permanently bool) error
	Mkdir(path string) error
	ListDir(path string) ([]string, error)
	GetPublicLink(path string) (string, error)
	CleanTrash() error
	UploadDir(ctx context.Context, localDir, remoteDir string) error
	GetDownloadScript(publicLink string, platform string, dst string) string
}

type StorageFactory func(root, token string) CloudStorage

type StorageInfo struct {
	Name        string
	Description string
	Factory     StorageFactory
}

var AvailableStorages = []StorageInfo{
	LocalStorageInfo,
	YandexStorageInfo,
}

func GetStorageInfoWithName(name string) (*StorageInfo, error) {
	for _, s := range AvailableStorages {
		if s.Name == name {
			return &s, nil
		}
	}

	return nil, errs.ErrStorageStorageNameNotFound
}
