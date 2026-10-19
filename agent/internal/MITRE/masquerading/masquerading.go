package masquerading

type Masquerading interface {
	Relocate() (string, error)
	Camouflage(path string) error
}

func New() Masquerading {
	return newMasquerading()
}
