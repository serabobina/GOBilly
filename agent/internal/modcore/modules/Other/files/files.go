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
	"log/slog"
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

	receiveCmd := &handler.DocFunction{
		Name:          "recvfile",
		Preview:       "Files_module.Receive_function.Preview",
		Documentation: "Files_module.Receive_function.Documentation",
		Command:       "/recvfile",
		Handler:       receive_command_handler,
	}

	m.AddCallbackFunction(browseFunc)
	m.AddDocFunction(uploadCmd)
	m.AddDocFunction(getInfoCmd)
	m.AddDocFunction(receiveCmd)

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

	buttons := utils.BuildPagination(h, "files", allButtons, 6, page, "dir_"+cd.ChatID+"_"+path, renderFunc)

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
			slog.Warn("cloud upload failed",
				slog.String("path", path),
				slog.String("remote_path", remotePath),
				slog.Int64("bytes", info.Size()),
				slog.String("chat_id", chatID),
				slog.String("error", err.Error()),
			)
			return deps.ControlChannel.EditMessage(statusMsg.MessageID, controlChannel.Message{
				ChatID: chatID,
				Text:   i18n.Tf("Files_module.Browse_function.UploadError", map[string]any{"Error": err.Error()}),
			})
		}

		slog.Info("file uploaded to cloud storage",
			slog.String("path", path),
			slog.String("remote_path", remotePath),
			slog.Int64("bytes", info.Size()),
			slog.String("chat_id", chatID),
		)

		return deps.ControlChannel.EditMessage(statusMsg.MessageID, controlChannel.Message{
			ChatID: chatID,
			Text:   i18n.Tf("Files_module.Browse_function.UploadSuccess", map[string]any{"Path": remotePath}),
		})
	}

	prs := utils.NewProcessing(deps, chatID)
	prs.Send()
	defer prs.Close()

	msg := controlChannel.MediaMessage{
		ChatID:   chatID,
		FilePath: path,
		FileName: filepath.Base(path),
	}

	if err := deps.ControlChannel.SendDocument(msg); err != nil {
		slog.Error("file upload to chat failed",
			slog.String("path", path),
			slog.String("chat_id", chatID),
			slog.String("error", err.Error()),
		)
		return err
	}

	slog.Info("file sent to chat",
		slog.String("path", path),
		slog.Int64("bytes", info.Size()),
		slog.String("chat_id", chatID),
	)
	return nil
}

func download_file(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, chatID, href, path string) error {
	start := time.Now()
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
		slog.Warn("file download request failed",
			slog.String("url", href),
			slog.String("chat_id", chatID),
			slog.String("error", err.Error()),
			slog.Duration("latency", time.Since(start)),
		)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Warn("file download got non-OK status",
			slog.String("url", href),
			slog.Int("status", resp.StatusCode),
			slog.String("chat_id", chatID),
			slog.Duration("latency", time.Since(start)),
		)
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

	n, err := io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		slog.Warn("file download failed mid-stream",
			slog.String("url", href),
			slog.String("path", path),
			slog.Int64("bytes_copied", n),
			slog.String("chat_id", chatID),
			slog.String("error", err.Error()),
			slog.Duration("latency", time.Since(start)),
		)
		return err
	}

	slog.Info("file downloaded",
		slog.String("url", href),
		slog.String("path", path),
		slog.Int64("bytes", n),
		slog.String("chat_id", chatID),
		slog.Duration("latency", time.Since(start)),
	)

	return nil
}

func receive_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	dstDir := strings.TrimSpace(cd.Args)

	if dstDir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			home = "/"
		}
		dstDir = home
	}

	if info, err := os.Stat(dstDir); err != nil || !info.IsDir() {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.Tf("Files_module.Receive_function.InvalidDir", map[string]any{"Path": dstDir}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	initMsg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.Tf("Files_module.Receive_function.Waiting", map[string]any{"Path": dstDir}),
		ReplyMarkup: &controlChannel.ReplyMarkup{
			Buttons: []controlChannel.Button{
				utils.GetCancelFileCaptureButton(),
			},
		},
	})
	if err != nil {
		return err
	}

	h.Registry.StartFileCapture(cd.ChatID, cd.FromUser, func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, fd controlChannel.FileData) error {
		return receive_file(ctx, deps, fd, dstDir, initMsg)
	}, true)

	return nil
}

func receive_file(ctx context.Context, deps *dependencies.Dependencies, fd controlChannel.FileData, dstDir string, initMsg controlChannel.MessageResult) error {
	start := time.Now()

	_ = deps.ControlChannel.DeleteMessage(initMsg.MessageID, fd.ChatID)

	name := fd.FileName
	if name == "" {
		name = fmt.Sprintf("file_%s", fd.FileID)
	}
	name = filepath.Base(name)
	if name == "." || name == ".." || name == string(filepath.Separator) {
		name = "received_file"
	}

	dstPath := filepath.Join(dstDir, name)
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		if _, err := os.Stat(dstPath); os.IsNotExist(err) {
			break
		}
		dstPath = filepath.Join(dstDir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
	statusMsg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: fd.ChatID,
		Text:   i18n.Tf("Files_module.Receive_function.Downloading", map[string]any{"Name": name}),
	})
	if err != nil {
		return err
	}

	err = deps.ControlChannel.GetFileToPath(fd.FileID, dstPath)

	_ = deps.ControlChannel.DeleteMessage(statusMsg.MessageID, fd.ChatID)

	if err != nil {
		os.Remove(dstPath)

		slog.Warn("receive file failed",
			slog.String("file_id", fd.FileID),
			slog.String("path", dstPath),
			slog.String("chat_id", fd.ChatID),
			slog.String("error", err.Error()),
			slog.Duration("latency", time.Since(start)),
		)

		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: fd.ChatID,
			Text:   i18n.Tf("Files_module.Receive_function.Error", map[string]any{"Error": err.Error()}),
		})
	}

	var size int64
	if info, statErr := os.Stat(dstPath); statErr == nil {
		size = info.Size()
	}

	slog.Info("file received to device",
		slog.String("file_id", fd.FileID),
		slog.String("path", dstPath),
		slog.Int64("bytes", size),
		slog.String("chat_id", fd.ChatID),
		slog.Duration("latency", time.Since(start)),
	)

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: fd.ChatID,
		Text: i18n.Tf("Files_module.Receive_function.Success", map[string]any{
			"Name": name,
			"Path": dstPath,
			"Size": fmt.Sprintf("%.2f MB", float64(size)/1024.0/1024.0),
		}),
	})
}
