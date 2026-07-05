package persistence

type Persistence interface {
	CheckExists() bool
	Setup() error
}

func New() Persistence {
	return newPersistence()
}
