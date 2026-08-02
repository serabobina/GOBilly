package uninstaller

type Uninstaller interface {
	Uninstall() error
}

func New() Uninstaller {
	return newUninstaller()
}
