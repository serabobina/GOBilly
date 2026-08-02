package storage

import (
	"Billy/domain/errs"
)

type CloudStorage interface {
	GetToken() string
	CheckTokenValid() error
	Exists(path string) (bool, error)
	IsFile(path string) (bool, error)
	IsDir(path string) (bool, error)
	Upload(localPath, remotePath string) error
	Download(remotePath, localPath string) error
	Delete(path string, permanently bool) error
	Mkdir(path string) error
	ListDir(path string) ([]string, error)
	GetPublicLink(path string) (string, error)
	CleanTrash() error
	UploadDir(localDir, remoteDir string) error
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
