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
		Preview:       "Files_module.Download",
		Documentation: "Files_module.Download.Documentation",
		Command:       "/download",
		Handler:       download_command_handler,
	}

	uploadCmd := &handler.DocFunction{
		Name:          "upload",
		Preview:       "Files_module.Upload",
		Documentation: "Files_module.Upload.Documentation",
		Command:       "/upload",
		Handler:       upload_command_handler,
	}

	getInfoCmd := &handler.DocFunction{
		Name:          "fileinfo",
		Preview:       "Files_module.Info",
		Documentation: "Files_module.Info.Documentation",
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
			Text:   i18n.Tf("Files_module.Error", map[string]string{"Error": err.Error()}),
		})
	}

	var allButtons []controlChannel.Button

	parentDir := filepath.Dir(path)
	if parentDir != path {
		name := utils.BuildHashedCallbackData("dir", parentDir)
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

		name := utils.BuildHashedCallbackData("file", fullPath)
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

	buttons := utils.BuildPagination(h, deps, allButtons, 6, page, "dir_"+cd.ChatID, renderFunc)

	markup := &controlChannel.ReplyMarkup{Buttons: buttons}
	markup.Buttons = append(markup.Buttons, utils.GetBackButton(cf.Parent.BackName))

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.Tf("Files_module.Browse_function.Path", map[string]string{"Path": path}),
		ReplyMarkup: markup,
	}
	return deps.ControlChannel.EditMessage(cd.MessageID, msg)
}

func render_file_info(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.Error", map[string]string{"Error": err.Error()}),
		})
	}

	sizeMB := float64(info.Size()) / 1024.0 / 1024.0

	dlName := utils.BuildHashedCallbackData("dl", path)
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: dlName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return download_file_callback(ctx, h, deps, cd, path)
		},
	}, handler.DefaultTTL)

	delName := utils.BuildHashedCallbackData("del", path)
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: delName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return delete_file(ctx, h, deps, cd, cf, path)
		},
	}, handler.DefaultTTL)

	backName := utils.BuildHashedCallbackData("dir", filepath.Dir(path))
	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: backName,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return render_dir(ctx, h, deps, cd, cf, filepath.Dir(path), 0)
		},
	}, handler.DefaultTTL)

	markup := &controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{
			{Name: dlName, Preview: i18n.T("Files_module.Download")},
			{Name: delName, Preview: i18n.T("Files_module.Delete")},
			{Name: backName, Preview: i18n.T("Common.Back")},
		},
	}

	text := i18n.Tf("Files_module.Info.Message", map[string]string{
		"Name": info.Name(),
		"Path": path,
		"Type": i18n.T("Files_module.Info.File"),
		"Size": fmt.Sprintf("%.2f MB", sizeMB),
		"Time": info.ModTime().Format("2006-01-02 15:04:05"),
		"Perm": info.Mode().String(),
	})

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        text,
		ReplyMarkup: markup,
	})
}

func download_file_callback(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	maxSize := deps.ControlChannel.GetMaxFileSize()
	if info.Size() > maxSize {
		prs := utils.NewProcessing(deps, cd.ChatID)
		prs.Send()
		defer prs.Close()

		remotePath := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), filepath.Base(path))
		if err := deps.CloudStorage.Upload(path, remotePath); err != nil {
			return deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text:   i18n.Tf("Files_module.Error", map[string]string{"Error": err.Error()}),
			})
		}

		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.Upload.CloudSuccess", map[string]string{"Path": remotePath}),
		})
	}

	prs := utils.NewProcessing(deps, cd.ChatID)
	prs.Send()
	defer prs.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	msg := controlChannel.MediaMessage{
		ChatID:    cd.ChatID,
		FileBytes: data,
		FileName:  filepath.Base(path),
	}

	return deps.ControlChannel.SendDocument(msg)
}

func delete_file(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction, path string) error {
	err := os.Remove(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.Error", map[string]string{"Error": err.Error()}),
		})
	}

	return render_dir(ctx, h, deps, cd, cf, filepath.Dir(path), 0)
}

func download_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	args := strings.Fields(cd.Args)
	if len(args) < 2 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Files_module.Download.InvalidArgs"),
		})
	}

	href := args[0]
	path := strings.Join(args[1:], " ")

	prs := utils.NewProcessing(deps, cd.ChatID)
	prs.Send()
	defer prs.Close()

	req, err := http.NewRequestWithContext(ctx, "GET", href, nil)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: fmt.Sprintf("HTTP Error: %s", resp.Status)})
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	out, err := os.Create(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.Tf("Files_module.Download.Success", map[string]string{"Path": path}),
	})
}

func upload_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	path := strings.TrimSpace(cd.Args)
	if path == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Files_module.Upload.InvalidArgs"),
		})
	}

	info, err := os.Stat(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	if info.IsDir() {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Files_module.Upload.IsDir"),
		})
	}

	maxSize := deps.ControlChannel.GetMaxFileSize()
	if info.Size() > maxSize {
		prs := utils.NewProcessing(deps, cd.ChatID)
		prs.Send()
		defer prs.Close()

		remotePath := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), filepath.Base(path))
		if err := deps.CloudStorage.Upload(path, remotePath); err != nil {
			return deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text:   i18n.Tf("Files_module.Error", map[string]string{"Error": err.Error()}),
			})
		}

		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.Tf("Files_module.Upload.CloudSuccess", map[string]string{"Path": remotePath}),
		})
	}

	prs := utils.NewProcessing(deps, cd.ChatID)
	prs.Send()
	defer prs.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	msg := controlChannel.MediaMessage{
		ChatID:    cd.ChatID,
		FileBytes: data,
		FileName:  filepath.Base(path),
	}

	return deps.ControlChannel.SendDocument(msg)
}

func fileinfo_command_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	path := strings.TrimSpace(cd.Args)
	if path == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Files_module.Info.InvalidArgs"),
		})
	}

	info, err := os.Stat(path)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{ChatID: cd.ChatID, Text: err.Error()})
	}

	sizeMB := float64(info.Size()) / 1024.0 / 1024.0
	fileType := i18n.T("Files_module.Info.File")
	if info.IsDir() {
		fileType = i18n.T("Files_module.Info.Directory")
	}

	text := i18n.Tf("Files_module.Info.Message", map[string]string{
		"Name": info.Name(),
		"Path": path,
		"Type": fileType,
		"Size": fmt.Sprintf("%.2f MB", sizeMB),
		"Time": info.ModTime().Format("2006-01-02 15:04:05"),
		"Perm": info.Mode().String(),
	})

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   text,
	})
}
