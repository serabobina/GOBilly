package microphone

import "context"

type MicrophoneDevice struct {
	ID          int
	Name        string
	Description string
}

type MicrophoneController interface {
	InstallFFmpeg() error
	GetDevices() ([]MicrophoneDevice, error)
	Record(ctx context.Context, deviceID int, durationSec int) ([]byte, error)
}

func New() MicrophoneController {
	return newMicrophoneController()
}
