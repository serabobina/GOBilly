package microphone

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
		Name:        "microphone",
		Preview:     "Microphone_module.Preview",
		Description: "Microphone_module.Description",
	}

	getMicrophonesFunc := &handler.CallbackFunction{
		Name:    "get_microphones",
		Preview: "Microphone_module.GetMicrophones_function.Preview",
		Handler: getMicrophones_function_handler,
	}

	recordMicrophoneFunc := &handler.DocFunction{
		Name:          "record_microphone",
		Preview:       "Microphone_module.RecordMicrophone_function.Preview",
		Documentation: "Microphone_module.RecordMicrophone_function.Documentation",
		Command:       "/record_microphone",
		Handler:       recordMicrophone_function_handler,
	}

	m.AddCallbackFunction(getMicrophonesFunc)
	m.AddDocFunction(recordMicrophoneFunc)

	return m
}

func getMicrophones_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	devices, err := deps.DevicesController.Microphone.GetDevices()
	if err != nil {
		return err
	}

	if len(devices) == 0 {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Microphone_module.GetMicrophones_function.NoDevices"),
			ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
		})
	}

	devicesText := ""
	for _, name := range devices {
		devicesText += fmt.Sprintf("%d) %s\n", name.ID+1, name.Name)
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Microphone_module.GetMicrophones_function.Success", map[string]string{
			"Devices": devicesText,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func recordMicrophone_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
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

	devices, err := deps.DevicesController.Microphone.GetDevices()
	if err != nil {
		return err
	}

	if errDev != nil || deviceID-1 < 0 || deviceID-1 >= len(devices) {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Microphone_module.RecordMicrophone_function.InvalidDeviceID"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	deviceID -= 1

	if errSec != nil || seconds <= 0 || seconds > 180 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Microphone_module.RecordMicrophone_function.InvalidArgs"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Microphone_module.RecordMicrophone_function.Started", map[string]string{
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

		audio, err := deps.DevicesController.Microphone.Record(bgCtx, devID, durationSec)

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
				audio, err = deps.DevicesController.Microphone.Record(retryCtx, devID, durationSec)
				if err != nil {
					deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
						ChatID: cd.ChatID,
						Text: i18n.Tf("Microphone_module.RecordMicrophone_function.Error", map[string]string{
							"Error": err.Error(),
						}),
						ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
					})
					return
				}
			default:
				deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
					ChatID: cd.ChatID,
					Text: i18n.Tf("Microphone_module.RecordMicrophone_function.Error", map[string]string{
						"Error": err.Error(),
					}),
					ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
				})
				return
			}
		}

		deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Microphone_module.RecordMicrophone_function.FinishedSending"),
		})

		defer deps.ControlChannel.DeleteMessage(msgID, cd.ChatID)

		audioMsg := controlChannel.MediaMessage{
			ChatID:      cd.ChatID,
			FileBytes:   audio,
			FileName:    "audio.mp3",
			ReplyMarkup: utils.GetCloseKeyboard(),
		}
		deps.ControlChannel.SendAudio(audioMsg)
	}(deviceID, seconds, msg.MessageID)

	return nil
}
