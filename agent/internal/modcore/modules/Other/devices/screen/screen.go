package screen

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/errs"
	"context"
	"fmt"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "screen",
		Preview:     "Screen_module.Preview",
		Description: "Screen_module.Description",
	}

	getResolutionFunc := &handler.CallbackFunction{
		Name:    "get_resolution",
		Preview: "Screen_module.GetResolution_function.Preview",
		Handler: getResolution_function_handler,
	}

	takeScreenshotFunc := &handler.CallbackFunction{
		Name:    "take_screenshot",
		Preview: "Screen_module.TakeScreenshot_function.Preview",
		Handler: takeScreenshot_function_handler,
	}

	m.AddCallbackFunction(getResolutionFunc)
	m.AddCallbackFunction(takeScreenshotFunc)

	return m
}

func getResolution_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {

	width, height, err := deps.DevicesController.Screen.GetResolution()
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Screen_module.GetResolution_function.Success", map[string]string{
			"Width":  fmt.Sprintf("%d", width),
			"Height": fmt.Sprintf("%d", height),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func takeScreenshot_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	prs := utils.NewProcessing(deps, cd.ChatID)
	if err := prs.Send(); err != nil {
		return err
	}

	img, err := deps.DevicesController.Screen.Capture()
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
					ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
				})
			}
			img, err = deps.DevicesController.Screen.Capture()
			if err != nil {
				return err
			}
		default:
			return err
		}
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Screen_module.TakeScreenshot_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
	if err != nil {
		return err
	}

	defer deps.ControlChannel.DeleteMessage(msg.MessageID, cd.ChatID)

	imgMsg := controlChannel.MediaMessage{
		ChatID:      cd.ChatID,
		FileBytes:   img,
		FileName:    "screenshot.jpg",
		ReplyMarkup: utils.GetCloseKeyboard(),
	}

	return deps.ControlChannel.SendPhoto(imgMsg)
}
