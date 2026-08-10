package microphone

type MicrophoneDevice struct {
	ID          int
	Name        string
	Description string
}

type MicrophoneController interface {
	GetDevices() ([]MicrophoneDevice, error)
	Record(deviceID int, durationSec int) ([]byte, error)
}

func New() MicrophoneController {
	return newMicrophoneController()
}
