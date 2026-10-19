package camera

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/errs"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "camera",
		Preview:     "Camera_module.Preview",
		Description: "Camera_module.Description",
	}

	getCamerasFunc := &handler.CallbackFunction{
		Name:    "get_cameras",
		Preview: "Camera_module.GetCameras_function.Preview",
		Handler: getCameras_function_handler,
	}

	takePhotoFunc := &handler.DocFunction{
		Name:          "take_photo",
		Preview:       "Camera_module.TakePhoto_function.Preview",
		Documentation: "Camera_module.TakePhoto_function.Documentation",
		Command:       "/take_photo",
		Handler:       takePhoto_function_handler,
	}

	recordVideoFunc := &handler.DocFunction{
		Name:          "record_video",
		Preview:       "Camera_module.RecordVideo_function.Preview",
		Documentation: "Camera_module.RecordVideo_function.Documentation",
		Command:       "/record_video",
		Handler:       recordVideo_function_handler,
	}

	m.AddCallbackFunction(getCamerasFunc)
	m.AddDocFunction(takePhotoFunc)
	m.AddDocFunction(recordVideoFunc)

	return m
}

func getCameras_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	devices, err := deps.DevicesController.Camera.GetDevices()
	if err != nil {
		return err
	}

	if len(devices) == 0 {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Camera_module.GetCameras_function.NoDevices"),
			ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
		})
	}

	devicesText := ""
	for _, name := range devices {
		devicesText += fmt.Sprintf("%d) %s\n", name.ID+1, name.Name)
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Camera_module.GetCameras_function.Success", map[string]string{
			"Devices": devicesText,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func takePhoto_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	args := strings.TrimSpace(cd.Args)
	if args == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	deviceID, errDev := strconv.Atoi(args)

	devices, err := deps.DevicesController.Camera.GetDevices()
	if err != nil {
		return err
	}

	if errDev != nil || deviceID-1 < 0 || deviceID-1 >= len(devices) {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Camera_module.TakePhoto_function.InvalidDeviceID"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	deviceID -= 1

	prs := utils.NewProcessing(deps, cd.ChatID)
	if err := prs.Send(); err != nil {
		return err
	}

	img, err := deps.DevicesController.Camera.CapturePhoto(ctx, deviceID)
	prs.Close()
	if err != nil {
		switch err {
		case errs.ErrDeviceControllerFFmpegNotFound:
			if installErr := utils.Install_ffmpeg(deps, cd.ChatID); installErr != nil {
				return deps.ControlChannel.SendMessage(controlChannel.Message{
					ChatID: cd.ChatID,
					Text: i18n.Tf("Devices_module.InstallFFmpeg_function.Error", map[string]string{
						"Error": installErr.Error(),
					}),
					ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
				})
			}
			img, err = deps.DevicesController.Camera.CapturePhoto(ctx, deviceID)
			if err != nil {
				return err
			}
		default:
			return err
		}
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Camera_module.TakePhoto_function.Success", map[string]string{
			"DeviceID": fmt.Sprintf("%d", deviceID+1),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
	if err != nil {
		return err
	}

	defer deps.ControlChannel.DeleteMessage(msg.MessageID, cd.ChatID)

	imgMsg := controlChannel.MediaMessage{
		ChatID:      cd.ChatID,
		FileBytes:   img,
		FileName:    "snapshot.jpg",
		ReplyMarkup: utils.GetCloseKeyboard(),
	}

	return deps.ControlChannel.SendPhoto(imgMsg)
}

func recordVideo_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	args := strings.Fields(strings.TrimSpace(cd.Args))
	if len(args) < 2 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	deviceID, errDev := strconv.Atoi(args[0])
	seconds, errSec := strconv.Atoi(args[1])

	devices, err := deps.DevicesController.Camera.GetDevices()
	if err != nil {
		return err
	}

	if errDev != nil || deviceID-1 < 0 || deviceID-1 >= len(devices) {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Camera_module.RecordVideo_function.InvalidDeviceID"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	deviceID -= 1

	if errSec != nil || seconds <= 0 || seconds > 180 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Camera_module.RecordVideo_function.InvalidDuration"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Camera_module.RecordVideo_function.Started", map[string]string{
			"DeviceID": fmt.Sprintf("%d", deviceID+1),
			"Seconds":  fmt.Sprintf("%d", seconds),
		}),
	})
	if err != nil {
		return err
	}

	go func(devID, durationSec int, msgID string) {
		hardwareTimeout := time.Duration(durationSec+10) * time.Second
		bgCtx, cancel := context.WithTimeout(context.Background(), hardwareTimeout)
		defer cancel()

		video, err := deps.DevicesController.Camera.RecordVideo(bgCtx, devID, durationSec)

		if err != nil {
			switch err {
			case errs.ErrDeviceControllerFFmpegNotFound:
				if installErr := utils.Install_ffmpeg(deps, cd.ChatID); installErr != nil {
					deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
						ChatID: cd.ChatID,
						Text: i18n.Tf("Devices_module.InstallFFmpeg_function.Error", map[string]string{
							"Error": installErr.Error(),
						}),
						ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
					})
					return
				}
				retryCtx, cancelRetry := context.WithTimeout(context.Background(), hardwareTimeout)
				defer cancelRetry()
				video, err = deps.DevicesController.Camera.RecordVideo(retryCtx, devID, durationSec)
				if err != nil {
					deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
						ChatID: cd.ChatID,
						Text: i18n.Tf("Camera_module.RecordVideo_function.Error", map[string]string{
							"Error": err.Error(),
						}),
						ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
					})
					return
				}
			default:
				deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
					ChatID: cd.ChatID,
					Text: i18n.Tf("Camera_module.RecordVideo_function.Error", map[string]string{
						"Error": err.Error(),
					}),
					ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
				})
				return
			}
		}

		deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Camera_module.RecordVideo_function.FinishedSending"),
		})

		defer deps.ControlChannel.DeleteMessage(msgID, cd.ChatID)

		videoMsg := controlChannel.MediaMessage{
			ChatID:      cd.ChatID,
			FileBytes:   video,
			FileName:    "video.mp4",
			ReplyMarkup: utils.GetCloseKeyboard(),
		}
		deps.ControlChannel.SendVideo(videoMsg)
	}(deviceID, seconds, msg.MessageID)

	return nil
}
