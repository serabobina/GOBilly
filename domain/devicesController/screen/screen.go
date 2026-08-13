package screen

type ScreenController interface {
	InstallFFmpeg() error
	GetResolution() (width, height int, err error)
	Capture() ([]byte, error)
}

func New() ScreenController {
	return newScreenController()
}
