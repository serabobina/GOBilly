package storage

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type LocalStorage struct {
	Root  string
	Token string
}

var LocalStorageInfo = StorageInfo{
	Name:        "LocalStorage",
	Description: "Local file system storage (for debug)",
	Factory:     LocalStorageFactory,
}

func NewLocalStorage(root, token string) *LocalStorage {
	return &LocalStorage{Root: filepath.Join(constants.HomeDir, root), Token: token}
}

func LocalStorageFactory(root, token string) CloudStorage {
	return NewLocalStorage(root, token)
}

func (l *LocalStorage) GetToken() string {
	return l.Token
}

func (l *LocalStorage) GetRoot() string {
	return l.Root
}

func (l *LocalStorage) resolve(remotePath string) (string, error) {
	// Normalize separators first: a path recorded by the Windows builder
	// ('\') would survive filepath.Join as a literal on Linux.
	fullPath := filepath.Join(l.Root, strings.ReplaceAll(remotePath, "\\", "/"))
	rel, err := filepath.Rel(l.Root, fullPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes storage root: %s", remotePath)
	}
	return fullPath, nil
}

func (l *LocalStorage) CheckTokenValid() error {
	if l.Token == "" {
		return errs.ErrStorageTokenInvalid
	}
	return nil
}
func (l *LocalStorage) Upload(ctx context.Context, localPath, remotePath string) error {
	fullPath, err := l.resolve(remotePath)
	if err != nil {
		return err
	}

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

func (l *LocalStorage) Download(ctx context.Context, remotePath, localPath string) error {
	srcPath, err := l.resolve(remotePath)
	if err != nil {
		return err
	}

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
	fullPath, err := l.resolve(path)
	if err != nil {
		return err
	}

	if permanently {
		return os.RemoveAll(fullPath)
	}

	trashName := filepath.Base(path) + "_" + time.Now().Format("2006-01-02_15-04-05")
	trashPath := filepath.Join(l.Root, ".trash", trashName)

	os.MkdirAll(filepath.Join(l.Root, ".trash"), 0755)

	return os.Rename(fullPath, trashPath)
}

func (l *LocalStorage) Mkdir(path string) error {
	fullPath, err := l.resolve(path)
	if err != nil {
		return err
	}
	return os.MkdirAll(fullPath, 0755)
}

func (l *LocalStorage) ListDir(path string) ([]string, error) {
	fullPath, err := l.resolve(path)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(fullPath)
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
	return l.resolve(path)
}

func (l *LocalStorage) CleanTrash() error {
	trashPath := filepath.Join(l.Root, ".trash")
	return os.RemoveAll(trashPath)
}
func (l *LocalStorage) Exists(path string) (bool, error) {
	fullPath, err := l.resolve(path)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (l *LocalStorage) IsFile(path string) (bool, error) {
	fullPath, err := l.resolve(path)
	if err != nil {
		return false, err
	}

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
	fullPath, err := l.resolve(path)
	if err != nil {
		return false, err
	}

	fileInfo, err := os.Stat(fullPath)

	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return fileInfo.IsDir(), nil
}

func (l *LocalStorage) UploadDir(ctx context.Context, localDir, remoteDir string) error {
	entries, err := os.ReadDir(localDir)

	if err != nil {
		return err
	}

	for _, entry := range entries {
		localPath := filepath.Join(localDir, entry.Name())
		// Remote paths must use '/' regardless of the builder's OS.
		remotePath := strings.ReplaceAll(remoteDir, "\\", "/") + "/" + entry.Name()

		if entry.IsDir() {
			if err := l.Mkdir(remotePath); err != nil {
				return err
			}

			if err := l.UploadDir(ctx, localPath, remotePath); err != nil {
				return err
			}

		} else {
			if err := l.Upload(ctx, localPath, remotePath); err != nil {
				return err
			}
		}
	}

	return nil
}

func (l *LocalStorage) GetDownloadScript(publicLink string, platform string, dst string) string {
	script_windows := "copy %s %s"
	script_linux := "cp %s %s"

	if platform == "windows" {
		return fmt.Sprintf(script_windows, publicLink, dst)
	}
	if platform == "linux" {
		return fmt.Sprintf(script_linux, publicLink, dst)
	}

	return ""
}
