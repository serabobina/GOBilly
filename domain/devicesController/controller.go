package devicesController

import (
	"Billy/domain/devicesController/camera"
	"Billy/domain/devicesController/keyboard"
	"Billy/domain/devicesController/microphone"
	"Billy/domain/devicesController/mouse"
	"Billy/domain/devicesController/screen"
	"Billy/domain/devicesController/shell"
)

type DevicesController struct {
	Keyboard   keyboard.KeyboardController
	Mouse      mouse.MouseController
	Screen     screen.ScreenController
	Microphone microphone.MicrophoneController
	Camera     camera.CameraController
	Shell      shell.ShellController
}

func NewDevicesController() *DevicesController {
	return &DevicesController{
		Keyboard:   keyboard.New(),
		Mouse:      mouse.New(),
		Screen:     screen.New(),
		Microphone: microphone.New(),
		Camera:     camera.New(),
		Shell:      shell.New(),
	}
}
