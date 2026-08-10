package screen

type ScreenController interface {
	GetResolution() (width, height int, err error)
	Capture() ([]byte, error)
}

func New() ScreenController {
	return newScreenController()
}
