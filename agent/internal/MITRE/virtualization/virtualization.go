package virtualization

type Virtualization interface {
	Check() bool
}

func New() Virtualization {
	return newVirtualization()
}
