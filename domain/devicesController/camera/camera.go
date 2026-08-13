package camera

import "context"

type CameraDevice struct {
	ID   int
	Name string
}

type CameraController interface {
	InstallFFmpeg() error
	GetDevices() ([]CameraDevice, error)
	CapturePhoto(ctx context.Context, deviceID int) ([]byte, error)
	RecordVideo(ctx context.Context, deviceID int, durationSec int) ([]byte, error)
}

func New() CameraController {
	return newCameraController()
}
