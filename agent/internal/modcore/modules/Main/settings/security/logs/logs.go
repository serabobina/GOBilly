package logs

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"errors"
	"fmt"
	"strings"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "logs",
		Preview:     "Logs_module.Preview",
		Description: "Logs_module.Description",
	}

	getLogsFunc := &handler.CallbackFunction{
		Name:    "getlogs",
		Preview: "Logs_module.GetLogs_function.Preview",
		Handler: getlogs_function_callback_handler,
	}
	m.AddCallbackFunction(getLogsFunc)
	return m
}

func getlogs_function_callback_handler(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	markup := controlChannel.ReplyMarkup{}

	logs_list, err := deps.StorageLogger.GetLogsList()
	if err != nil {
		return err
	}

	for _, f := range logs_list {
		log_date, err := parseLogDateTime(f)

		if err != nil {
			continue
		}

		preview := fmt.Sprintf("Log %s", log_date)
		name := utils.BuildHashedCallbackData("getlogs", log_date)

		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: name,
			Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
				return logger_printer(h, deps, cd, f)
			},
		}, handler.DefaultTTL)

		b := controlChannel.Button{
			Name:    name,
			Preview: preview,
		}
		markup.Buttons = append(markup.Buttons, b)
	}

	msg_text := i18n.T("Logs_module.GetLogs_function.Description")

	if len(logs_list) == 0 {
		msg_text = i18n.T("Logs_module.GetLogs_function.NoLogsYet")
	}

	markup.Buttons = append(markup.Buttons, utils.GetBackButton(cf.Parent.BackName))

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        msg_text,
		ReplyMarkup: &markup,
	}
	return deps.ControlChannel.EditMessage(cd.MessageID, msg)
}

func parseLogDateTime(filename string) (string, error) {
	afterLogs, found := strings.CutPrefix(filename, "logs_")
	if !found {
		return "", fmt.Errorf("invalid filename prefix")
	}

	dateTime, _, found := strings.Cut(afterLogs, ".log.encrypted")
	if !found {
		return "", fmt.Errorf("invalid filename suffix")
	}

	return dateTime, nil
}

func logger_printer(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, fileName string) error {
	logData, err := deps.StorageLogger.GetLogContent(fileName)

	if err != nil {
		return errors.New(i18n.T("Logs_module.GetLogs_function.InvalidLog"))
	}

	logEntry := string(logData)

	msg := controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Logs_module.GetLogs_function.LogEntry", map[string]string{
			"LogName":  fileName,
			"LogEntry": logEntry,
		}),
		ReplyMarkup: &controlChannel.ReplyMarkup{Buttons: []controlChannel.Button{
			utils.CreateCloseButton(h, deps, cd.MessageID, cd.ChatID),
		}},
	}
	return deps.ControlChannel.SendMessage(msg)
}
