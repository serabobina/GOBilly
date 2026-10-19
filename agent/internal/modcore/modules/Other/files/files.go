package files

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "files",
		Preview:     "Files_module.Preview",
		Description: "Files_module.Description",
	}

	browseFunc := &handler.CallbackFunction{
		Name:    "browse",
		Preview: "Files_module.Browse_function.Preview",
		Handler: browse_entry_handler,
	}

	downloadCmd := &handler.DocFunction{
		Name:          "download",
		Preview:       "Files_module.Download_function.Preview",
		Documentation: "Files_module.Download_function.Documentation",
		Command:       "/download",
		Handler:       download_command_handler,
	}

	uploadCmd := &handler.DocFunction{
		Name:          "upload",
		Preview:       "Files_module.Upload_function.Preview",
		Documentation: "Files_module.Upload_function.Documentation",
		Command:       "/upload",
		Handler:       upload_command_handler,
	}

	getInfoCmd := &handler.DocFunction{
		Name:          "fileinfo",
		Preview:       "Files_module.FileInfo_function.Preview",
		Documentation: "Files_module.FileInfo_function.Documentation",
		Command:       "/fileinfo",
		Handler:       fileinfo_command_handler,
	}

	m.AddCallbackFunction(browseFunc)
	m.AddDocFunction(downloadCmd)
	m.AddDocFunction(uploadCmd)
	m.AddDocFunction(getInfoCmd)

	return m
}

func browse_entry_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	startDir, err := os.UserHomeDir()
	if err != nil || startDir == "" {
		startDir = "/"
	}
	return render_dir(ctx, h, deps, cd, cf, startDir, 0)
}

func render_dir(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction, path string, page int) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.FileInfo_function.Error", map[string]any{"Error": err.Error()}),
		})
	}

	var allButtons []controlChannel.Button

	parentDir := filepath.Dir(path)
	if parentDir != path {
		name := utils.BuildHashedCallbackData("files", "dir", parentDir)
		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: name,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				return render_dir(ctx, h, deps, cd, cf, parentDir, 0)
			},
		}, handler.DefaultTTL)
		allButtons = append(allButtons, controlChannel.Button{Name: name, Preview: "📁 .."})
	}

	for _, e := range entries {
		fullPath := filepath.Join(path, e.Name())
		preview := "📄 " + e.Name()
		if e.IsDir() {
			preview = "📁 " + e.Name()
		}

		name := utils.BuildHashedCallbackData("files", "file", fullPath)
		capturedPath := fullPath
		capturedIsDir := e.IsDir()

		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: name,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				if capturedIsDir {
					return render_dir(ctx, h, deps, cd, cf, capturedPath, 0)
				}
				return render_file_info(ctx, h, deps, cd, cf, capturedPath)
			},
		}, handler.DefaultTTL)
		allButtons = append(allButtons, controlChannel.Button{Name: name, Preview: preview})
	}

	renderFunc := func(p int) error {
		return render_dir(ctx, h, deps, cd, cf, path, p)
	}

	buttons := utils.BuildPagination(h, "files", allButtons, 6, page, "dir_"+cd.ChatID, renderFunc)

	markup := &controlChannel.ReplyMarkup{Buttons: buttons}
	markup.Buttons = append(markup.Buttons, utils.GetBackButton(cf.Parent.BackName))

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.Tf("Files_module.Browse_function.Path", map[string]any{"Path": path}),
		ReplyMarkup: markup,
	}
	return deps.ControlChannel.EditMessage(cd.MessageID, msg)
}

func render_file_info(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction, path string) error {
	if _, err := os.Stat(path); err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.FileInfo_function.Error", map[string]any{"Error": err.Error()}),
		})
	}

	ulName := utils.BuildHashedCallbackData("files", "dl", path)
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: ulName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return upload_file(ctx, h, deps, cd.ChatID, path)
		},
	}, handler.DefaultTTL)

	delName := utils.BuildHashedCallbackData("files", "del", path)
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: delName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return delete_file(ctx, h, deps, cd, cf, path)
		},
	}, handler.DefaultTTL)

	backName := utils.BuildHashedCallbackData("files", "dir", filepath.Dir(path))
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: backName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return render_dir(ctx, h, deps, cd, cf, filepath.Dir(path), 0)
		},
	}, handler.DefaultTTL)

	markup := &controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{
			{Name: ulName, Preview: i18n.T("Files_module.Upload_function.Preview")},
			{Name: delName, Preview: i18n.T("Files_module.Browse_function.Delete")},
			{Name: backName, Preview: i18n.T("Common.Back")},
		},
	}

	text, err := get_file_info(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Files_module.FileInfo_function.Error", map[string]any{
				"Error": err.Error(),
			}),
		})
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        text,
		ReplyMarkup: markup,
	})
}

func delete_file(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction, path string) error {
	if err := os.Remove(path); err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.Browse_function.DeleteError", map[string]any{"Error": err.Error()}),
		})
	}

	return render_dir(ctx, h, deps, cd, cf, filepath.Dir(path), 0)
}

func download_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	args := strings.Fields(cd.Args)
	if len(args) < 2 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Errors.InvalidArgs"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}
	href := args[0]
	path := strings.Join(args[1:], " ")

	if err := download_file(ctx, h, deps, cd.ChatID, href, path); err != nil {
		return err
	}
	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.Tf("Files_module.Download_function.Success", map[string]any{"Path": path}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
}

func upload_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	path := strings.TrimSpace(cd.Args)
	if path == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Files_module.Upload_function.InvalidPath"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	return upload_file(ctx, h, deps, cd.ChatID, path)
}

func fileinfo_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	path := strings.TrimSpace(cd.Args)
	if path == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Files_module.Upload_function.InvalidPath"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	if _, err := os.Stat(path); err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Files_module.FileInfo_function.Error", map[string]any{
				"Error": err.Error(),
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	text, err := get_file_info(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Files_module.FileInfo_function.Error", map[string]any{
				"Error": err.Error(),
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}
	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   text,
	})
}

func get_file_info(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	sizeMB := float64(info.Size()) / 1024.0 / 1024.0
	fileType := i18n.T("Files_module.Browse_function.File")
	if info.IsDir() {
		fileType = i18n.T("Files_module.Browse_function.Directory")
	}

	text := i18n.Tf("Files_module.FileInfo_function.Message", map[string]any{
		"Name": info.Name(),
		"Path": path,
		"Type": fileType,
		"Size": fmt.Sprintf("%.2f MB", sizeMB),
		"Time": info.ModTime().Format("2006-01-02 15:04:05"),
		"Perm": info.Mode().String(),
	})

	return text, nil
}

func upload_file(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, chatID, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("cannot upload a directory")
	}

	maxSize := deps.ControlChannel.GetMaxFileSize()
	if info.Size() > maxSize {
		statusMsg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
			ChatID: chatID,
			Text:   i18n.T("Files_module.Browse_function.Upload"),
		})
		if err != nil {
			return err
		}

		prs := utils.NewProcessing(deps, chatID)
		prs.Send()
		defer prs.Close()

		remotePath := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), filepath.Base(path))
		index := 1

		for {
			exists, err := deps.CloudStorage.IsFile(remotePath)
			if err != nil || !exists {
				break
			}
			remotePath = fmt.Sprintf("uploads/%d_%d_%s", time.Now().Unix(), index, filepath.Base(path))
			index++
		}

		dirPath := filepath.ToSlash(filepath.Dir(remotePath))
		exists, err := deps.CloudStorage.IsDir(dirPath)
		if err != nil {
			return err
		}
		if !exists {
			if err := deps.CloudStorage.Mkdir(dirPath); err != nil {
				return err
			}
		}

		if err := deps.CloudStorage.Upload(ctx, path, remotePath); err != nil {
			return deps.ControlChannel.EditMessage(statusMsg.MessageID, controlChannel.Message{
				ChatID: chatID,
				Text:   i18n.Tf("Files_module.Browse_function.UploadError", map[string]any{"Error": err.Error()}),
			})
		}

		return deps.ControlChannel.EditMessage(statusMsg.MessageID, controlChannel.Message{
			ChatID: chatID,
			Text:   i18n.Tf("Files_module.Browse_function.UploadSuccess", map[string]any{"Path": remotePath}),
		})
	}

	prs := utils.NewProcessing(deps, chatID)
	prs.Send()
	defer prs.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	msg := controlChannel.MediaMessage{
		ChatID:    chatID,
		FileBytes: data,
		FileName:  filepath.Base(path),
	}

	return deps.ControlChannel.SendDocument(msg)
}

func download_file(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, chatID, href, path string) error {
	prs := utils.NewProcessing(deps, chatID)
	prs.Send()
	defer prs.Close()

	req, err := http.NewRequestWithContext(ctx, "GET", href, nil)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: chatID,
			Text:   fmt.Sprintf("HTTP Error: %s", resp.Status),
		})
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	out, err := os.Create(path)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		return err
	}

	return nil
}
