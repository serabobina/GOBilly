package camera

type CameraDevice struct {
	ID   int
	Name string
}

type CameraController interface {
	GetDevices() ([]CameraDevice, error)
	CapturePhoto(deviceID int) ([]byte, error)
	RecordVideo(deviceID int, durationSec int) ([]byte, error)
}

func New() CameraController {
	return newCameraController()
}
