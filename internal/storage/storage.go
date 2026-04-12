package storage

type CloudStorage interface {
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
}
