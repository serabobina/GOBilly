package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

type LocalStorage struct {
	root  string
	token string
}

var LocalStorageInfo = StorageInfo{
	Name:        "LocalStorage",
	Description: "Local file system storage (for debug)",
	Factory:     NewLocalStorageFactory(),
}

func NewLocalStorage(root, token string) *LocalStorage {
	return &LocalStorage{root: root, token: token}
}

func NewLocalStorageFactory() StorageFactory {
	return func(root, token string) CloudStorage {
		return NewLocalStorage(root, token)
	}
}

func (l *LocalStorage) CheckTokenValid() error {
	if l.token == "" {
		return errors.New("Invalid Token")
	}
	return nil
}

func (l *LocalStorage) Upload(localPath, remotePath string) error {
	fullPath := filepath.Join(l.root, remotePath)

	os.MkdirAll(filepath.Dir(fullPath), 0755)

	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (l *LocalStorage) Download(remotePath, localPath string) error {
	srcPath := filepath.Join(l.root, remotePath)

	os.MkdirAll(filepath.Dir(localPath), 0755)

	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (l *LocalStorage) Delete(path string, permanently bool) error {
	fullPath := filepath.Join(l.root, path)

	if permanently {
		return os.RemoveAll(fullPath)
	}

	trashName := filepath.Base(path) + "_" + time.Now().Format("2006-01-02_15-04-05")
	trashPath := filepath.Join(l.root, ".trash", trashName)

	os.MkdirAll(filepath.Join(l.root, ".trash"), 0755)

	return os.Rename(fullPath, trashPath)
}

func (l *LocalStorage) Mkdir(path string) error {
	return os.MkdirAll(filepath.Join(l.root, path), 0755)
}

func (l *LocalStorage) ListDir(path string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(l.root, path))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, nil
}

func (l *LocalStorage) GetPublicLink(path string) (string, error) {
	return filepath.Join(l.root, path), nil
}

func (l *LocalStorage) CleanTrash() error {
	trashPath := filepath.Join(l.root, ".trash")
	return os.RemoveAll(trashPath)
}

func (l *LocalStorage) Exists(path string) (bool, error) {
	fullPath := filepath.Join(l.root, path)
	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (l *LocalStorage) IsFile(path string) (bool, error) {
	fullPath := filepath.Join(l.root, path)

	fileInfo, err := os.Stat(fullPath)

	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return !fileInfo.IsDir(), nil
}

func (l *LocalStorage) IsDir(path string) (bool, error) {
	fullPath := filepath.Join(l.root, path)

	fileInfo, err := os.Stat(fullPath)

	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return fileInfo.IsDir(), nil
}

func (l *LocalStorage) UploadDir(localDir, remoteDir string) error {
	entries, err := os.ReadDir(localDir)

	if err != nil {
		return err
	}

	for _, entry := range entries {
		localPath := filepath.Join(localDir, entry.Name())
		remotePath := filepath.Join(remoteDir, entry.Name())

		if entry.IsDir() {
			if err := l.Mkdir(remotePath); err != nil {
				return err
			}

			if err := l.UploadDir(localPath, remotePath); err != nil {
				return err
			}

		} else {
			if err := l.Upload(localPath, remotePath); err != nil {
				return err
			}
		}
	}

	return nil
}
