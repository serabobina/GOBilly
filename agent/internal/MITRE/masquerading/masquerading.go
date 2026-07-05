package masquerading

type Masquerading interface {
	MigrateAndHide(originalPath string) error
}

func New() Masquerading {
	return newMasquerading()
}
