package mouse

type MouseController interface {
	GetPosition() (x, y int, err error)
	MoveTo(x, y int) error
	Click(button string) error
	DoubleClick() error
	PressDown() error
	ReleaseUp() error
	BlockMouse(block bool) error
}

func New() MouseController {
	return newMouseController()
}
