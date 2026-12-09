package controlChannel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SevereCloud/vksdk/v2/api"
	"github.com/SevereCloud/vksdk/v2/api/params"
	"github.com/SevereCloud/vksdk/v2/events"
	"github.com/SevereCloud/vksdk/v2/longpoll-bot"
)

type VKControlChannel struct {
	token        string
	vk           *api.VK
	uploadClient *http.Client
	mu           sync.Mutex
	ctx          context.Context
	cancel       context.CancelFunc
	running      bool
}

type vkPayload struct {
	Cmd string `json:"cmd"`
}

func NewVKControlChannel(cfg ControlChannelConfig) (*VKControlChannel, error) {
	vk := api.NewVK(cfg.Token)

	uploadClient := &http.Client{Timeout: 60 * time.Second}

	if cfg.ProxyURL != "" {
		proxyURL, err := url.Parse(cfg.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy url: %w", err)
		}
		transport := &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
		// Timeout matches the non-proxy SDK client; without it a stalled
		// connection freezes every API call indefinitely.
		vk.Client = &http.Client{
			Transport: transport,
			Timeout:   60 * time.Second,
		}
		uploadClient.Transport = transport
	}

	_, err := vk.GroupsGetByID(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create VK bot: %w", err)
	}

	return &VKControlChannel{
		token:        cfg.Token,
		vk:           vk,
		uploadClient: uploadClient,
	}, nil
}

func sanitizeHTML(text string) string {
	replacer := strings.NewReplacer(
		"<b>", "", "</b>", "",
		"<i>", "", "</i>", "",
		"<code>", "", "</code>", "",
		"&lt;", "<", "&gt;", ">",
	)
	return replacer.Replace(text)
}

func (v *VKControlChannel) SendMessage(msg Message) error {
	_, err := v.SendMessageWithResult(msg)
	return err
}

func (v *VKControlChannel) SendMessageWithResult(msg Message) (MessageResult, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	peerID, err := strconv.Atoi(msg.ChatID)
	if err != nil {
		return MessageResult{}, fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	text := sanitizeHTML(msg.Text)
	const maxLen = 4096
	parts := splitTextRunes(text, maxLen)

	var lastMsgID int
	for i, part := range parts {
		b := params.NewMessagesSendBuilder()
		b.PeerID(peerID)
		b.RandomID(int(rand.Int31()))
		b.Message(part)

		if i == len(parts)-1 && msg.ReplyMarkup != nil {
			if keyboard := buildVKKeyboard(msg.ReplyMarkup); keyboard != "" {
				b.Keyboard(keyboard)
			}
		}

		res, err := v.vk.MessagesSend(b.Params)
		if err != nil {
			return MessageResult{}, err
		}
		lastMsgID = res
	}

	return MessageResult{MessageID: strconv.Itoa(lastMsgID)}, nil
}

func (v *VKControlChannel) EditMessage(msgID string, msg Message) error {
	peerID, err := strconv.Atoi(msg.ChatID)
	if err != nil {
		return err
	}
	messageID, err := strconv.Atoi(msgID)
	if err != nil {
		return err
	}

	b := params.NewMessagesEditBuilder()
	b.PeerID(peerID)
	b.ConversationMessageID(messageID)
	b.Message(sanitizeHTML(msg.Text))

	if keyboard := buildVKKeyboard(msg.ReplyMarkup); keyboard != "" {
		b.Keyboard(keyboard)
	}

	_, err = v.vk.MessagesEdit(b.Params)
	return err
}

func (v *VKControlChannel) DeleteMessage(msgID string, chatID string) error {
	peerID, err := strconv.Atoi(chatID)
	if err != nil {
		return err
	}
	messageID, err := strconv.Atoi(msgID)
	if err != nil {
		return err
	}

	b := params.NewMessagesDeleteBuilder()
	b.PeerID(peerID)
	b.ConversationMessageIDs([]int{messageID})
	b.DeleteForAll(true)

	_, err = v.vk.MessagesDelete(b.Params)
	return err
}

func buildVKKeyboard(markup *ReplyMarkup) string {
	// Return "" when no buttons are requested: callers gate on a non-empty
	// result, so a non-empty-but-empty keyboard JSON here would attach a
	// dead inline keyboard to every message.
	if markup == nil || (len(markup.Rows) == 0 && len(markup.Buttons) == 0) {
		return ""
	}

	type vkAction struct {
		Type    string `json:"type"`
		Label   string `json:"label"`
		Payload string `json:"payload"`
	}
	type vkButton struct {
		Action vkAction `json:"action"`
		Color  string   `json:"color,omitempty"`
	}
	type vkKeyboard struct {
		OneTime bool         `json:"one_time"`
		Inline  bool         `json:"inline"`
		Buttons [][]vkButton `json:"buttons"`
	}

	k := vkKeyboard{Inline: true}

	if len(markup.Rows) > 0 {
		for _, row := range markup.Rows {
			var vkRow []vkButton
			for _, btn := range row {
				payload, _ := json.Marshal(vkPayload{Cmd: btn.Name})
				vkRow = append(vkRow, vkButton{
					Action: vkAction{Type: "callback", Label: btn.Preview, Payload: string(payload)},
					Color:  "secondary",
				})
			}
			k.Buttons = append(k.Buttons, vkRow)
		}
	} else {
		cols := int(len(markup.Buttons)-1)/int(6) + 1
		if len(markup.Buttons) > 3 && cols == 1 {
			cols = 2
		}

		var currentRow []vkButton
		for i, btn := range markup.Buttons {
			payload, _ := json.Marshal(vkPayload{Cmd: btn.Name})
			currentRow = append(currentRow, vkButton{
				Action: vkAction{Type: "callback", Label: btn.Preview, Payload: string(payload)},
				Color:  "secondary",
			})

			if len(currentRow) == cols || i == len(markup.Buttons)-1 {
				k.Buttons = append(k.Buttons, currentRow)
				currentRow = nil
			}
		}
	}

	if len(k.Buttons) > 6 {
		k.Buttons = k.Buttons[:6]
	}

	bytes, _ := json.Marshal(k)
	return string(bytes)
}

func createTempFile(data []byte, forceExt string) (string, error) {
	fileName := fmt.Sprintf("vk_media_%d%s", time.Now().UnixNano(), forceExt)
	tmpPath := filepath.Join(os.TempDir(), fileName)
	err := os.WriteFile(tmpPath, data, 0644)
	return tmpPath, err
}

func (v *VKControlChannel) uploadMultipartFile(filePath string, fieldName string, uploadURL string) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile(fieldName, filepath.Base(filePath))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	writer.Close()

	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := v.uploadClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (v *VKControlChannel) uploadDocTemp(msg MediaMessage, docType string, forceExt string) error {
	peerID, _ := strconv.Atoi(msg.ChatID)

	ext := forceExt
	if ext == "" {
		ext = filepath.Ext(msg.FileName)
		if ext == "" {
			ext = ".dat"
		}
	}

	tmpPath, err := createTempFile(msg.FileBytes, ext)
	if err != nil {
		return err
	}
	defer os.Remove(tmpPath)

	serverB := params.NewDocsGetMessagesUploadServerBuilder()
	serverB.Type(docType)
	serverB.PeerID(peerID)
	uploadServer, err := v.vk.DocsGetMessagesUploadServer(serverB.Params)
	if err != nil {
		return err
	}

	respBody, err := v.uploadMultipartFile(tmpPath, "file", uploadServer.UploadURL)
	if err != nil {
		return err
	}

	var uploaded struct {
		File string `json:"file"`
	}
	json.Unmarshal(respBody, &uploaded)

	if uploaded.File == "" {
		return fmt.Errorf("VK API reject: %s", string(respBody))
	}

	saveB := params.NewDocsSaveBuilder()
	saveB.File(uploaded.File)
	saveB.Title(filepath.Base(tmpPath))
	savedDoc, err := v.vk.DocsSave(saveB.Params)
	if err != nil {
		return err
	}

	var attachment string
	if savedDoc.Type == "audio_message" {
		attachment = fmt.Sprintf("audio_message%d_%d", savedDoc.AudioMessage.OwnerID, savedDoc.AudioMessage.ID)
	} else {
		attachment = fmt.Sprintf("doc%d_%d", savedDoc.Doc.OwnerID, savedDoc.Doc.ID)
	}

	sendB := params.NewMessagesSendBuilder()
	sendB.PeerID(peerID)
	sendB.RandomID(int(rand.Int31()))
	sendB.Message(sanitizeHTML(msg.Caption))
	sendB.Attachment(attachment)

	if keyboard := buildVKKeyboard(msg.ReplyMarkup); keyboard != "" {
		sendB.Keyboard(keyboard)
	}

	_, err = v.vk.MessagesSend(sendB.Params)
	return err
}

func (v *VKControlChannel) SendDocument(msg MediaMessage) error {
	return v.uploadDocTemp(msg, "doc", "")
}

func (v *VKControlChannel) SendVideo(msg MediaMessage) error {
	return v.uploadDocTemp(msg, "doc", ".mp4")
}

func (v *VKControlChannel) SendAudio(msg MediaMessage) error {
	return v.uploadDocTemp(msg, "audio_message", ".wav")
}

func (v *VKControlChannel) SendPhoto(msg MediaMessage) error {
	peerID, _ := strconv.Atoi(msg.ChatID)

	tmpPath, err := createTempFile(msg.FileBytes, ".png")
	if err != nil {
		return err
	}
	defer os.Remove(tmpPath)

	serverB := params.NewPhotosGetMessagesUploadServerBuilder()
	serverB.PeerID(peerID)
	uploadServer, err := v.vk.PhotosGetMessagesUploadServer(serverB.Params)
	if err != nil {
		return err
	}

	respBody, err := v.uploadMultipartFile(tmpPath, "photo", uploadServer.UploadURL)
	if err != nil {
		return err
	}

	var uploaded struct {
		Server int    `json:"server"`
		Photo  string `json:"photo"`
		Hash   string `json:"hash"`
	}
	json.Unmarshal(respBody, &uploaded)

	if uploaded.Photo == "" || uploaded.Photo == "[]" {
		return fmt.Errorf("VK API reject: %s", string(respBody))
	}

	saveB := params.NewPhotosSaveMessagesPhotoBuilder()
	saveB.Server(uploaded.Server)
	saveB.Photo(uploaded.Photo)
	saveB.Hash(uploaded.Hash)
	savedPhotos, err := v.vk.PhotosSaveMessagesPhoto(saveB.Params)
	if err != nil {
		return err
	}
	if len(savedPhotos) == 0 {
		return fmt.Errorf("VK API returned no saved photos")
	}

	attachment := fmt.Sprintf("photo%d_%d", savedPhotos[0].OwnerID, savedPhotos[0].ID)

	sendB := params.NewMessagesSendBuilder()
	sendB.PeerID(peerID)
	sendB.RandomID(int(rand.Int31()))
	sendB.Message(sanitizeHTML(msg.Caption))
	sendB.Attachment(attachment)

	if keyboard := buildVKKeyboard(msg.ReplyMarkup); keyboard != "" {
		sendB.Keyboard(keyboard)
	}

	_, err = v.vk.MessagesSend(sendB.Params)
	return err
}

func (v *VKControlChannel) downloadDocToFile(fileID, dstPath string, writer func(io.Writer, io.Reader) error) error {
	b := params.NewDocsGetByIDBuilder()
	b.Docs([]string{fileID})

	docs, err := v.vk.DocsGetByID(b.Params)
	if err != nil {
		return fmt.Errorf("failed to get doc info: %w", err)
	}
	if len(docs) == 0 {
		return fmt.Errorf("document not found: %s", fileID)
	}

	docURL := docs[0].URL
	if docURL == "" {
		return fmt.Errorf("document download url is empty")
	}

	resp, err := v.vk.Client.Get(docURL)
	if err != nil {
		return fmt.Errorf("failed to download doc: %w", err)
	}
	defer resp.Body.Close()

	// An expired CDN link answers 403/404 with an error page; without this
	// check the page body would be returned as if it were the file.
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("doc download failed with status: %d", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return err
	}
	out, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer out.Close()

	if writer != nil {
		return writer(out, resp.Body)
	}

	_, err = io.Copy(out, resp.Body)
	return err
}

func (v *VKControlChannel) GetFileBytes(fileID string) ([]byte, error) {
	var data []byte
	err := v.downloadDocToFile(fileID, filepath.Join(os.TempDir(), fmt.Sprintf("vk_doc_%d", time.Now().UnixNano())), func(_ io.Writer, body io.Reader) error {
		var readErr error
		data, readErr = io.ReadAll(body)
		return readErr
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (v *VKControlChannel) GetFileToPath(fileID string, dstPath string) error {
	return v.downloadDocToFile(fileID, dstPath, nil)
}

func (v *VKControlChannel) Run(ctx context.Context, callbackDataChan CallbackDataChan, commandDataChan CommandDataChan, textDataChan TextDataChan, fileDataChan FileDataChan) error {
	v.mu.Lock()
	if v.running {
		v.mu.Unlock()
		return fmt.Errorf("vk control channel is already running")
	}
	v.ctx, v.cancel = context.WithCancel(ctx)
	v.running = true
	v.mu.Unlock()

	defer func() {
		v.mu.Lock()
		v.running = false
		v.mu.Unlock()
		if v.cancel != nil {
			v.cancel()
		}
	}()

	groups, err := v.vk.GroupsGetByID(nil)
	if err != nil || len(groups) == 0 {
		return fmt.Errorf("failed to get group info")
	}

	lp, err := longpoll.NewLongPoll(v.vk, groups[0].ID)
	if err != nil {
		return err
	}

	lp.MessageNew(func(_ context.Context, obj events.MessageNewObject) {
		v.handleMessage(obj, commandDataChan, textDataChan, fileDataChan)
	})

	lp.MessageEvent(func(_ context.Context, obj events.MessageEventObject) {
		v.handleCallback(obj, callbackDataChan)
	})

	go func() {
		<-v.ctx.Done()
		lp.Shutdown()
	}()

	return lp.Run()
}

func (v *VKControlChannel) handleMessage(obj events.MessageNewObject, commandDataChan CommandDataChan, textDataChan TextDataChan, fileDataChan FileDataChan) {
	msg := obj.Message

	if len(msg.Attachments) > 0 {
		for _, attach := range msg.Attachments {
			if attach.Type == "doc" {
				fd := FileData{
					FileID:    fmt.Sprintf("%d_%d", attach.Doc.OwnerID, attach.Doc.ID),
					FileName:  attach.Doc.Title,
					FileSize:  attach.Doc.Size,
					ChatID:    strconv.Itoa(msg.PeerID),
					MessageID: strconv.Itoa(msg.ConversationMessageID),
					FromUser:  strconv.Itoa(msg.FromID),
				}
				select {
				case <-v.ctx.Done():
					return
				case fileDataChan <- fd:
					return
				}
			}
		}
	}

	if strings.HasPrefix(msg.Text, "/") {
		parts := strings.Fields(msg.Text)
		args := ""
		if len(parts) > 1 {
			args = strings.Join(parts[1:], " ")
		}
		cd := CommandData{
			Name:      strings.TrimPrefix(parts[0], "/"),
			Args:      args,
			ChatID:    strconv.Itoa(msg.PeerID),
			MessageID: strconv.Itoa(msg.ConversationMessageID),
			FromUser:  strconv.Itoa(msg.FromID),
			Raw:       msg.Text,
		}
		select {
		case <-v.ctx.Done():
			return
		case commandDataChan <- cd:
		}
	} else if msg.Text != "" {
		td := TextData{
			Text:      msg.Text,
			ChatID:    strconv.Itoa(msg.PeerID),
			MessageID: strconv.Itoa(msg.ConversationMessageID),
			FromUser:  strconv.Itoa(msg.FromID),
		}
		select {
		case <-v.ctx.Done():
			return
		case textDataChan <- td:
		}
	}
}

func (v *VKControlChannel) handleCallback(obj events.MessageEventObject, callbackDataChan CallbackDataChan) {
	var payload vkPayload
	json.Unmarshal(obj.Payload, &payload)

	cd := CallbackData{
		Name:      payload.Cmd,
		ChatID:    strconv.Itoa(obj.PeerID),
		MessageID: strconv.Itoa(obj.ConversationMessageID),
		FromUser:  strconv.Itoa(obj.UserID),
	}

	v.vk.MessagesSendMessageEventAnswer(api.Params{
		"event_id": obj.EventID,
		"user_id":  obj.UserID,
		"peer_id":  obj.PeerID,
	})

	select {
	case <-v.ctx.Done():
		return
	case callbackDataChan <- cd:
	}
}

func (v *VKControlChannel) GetPaginationLimit() int {
	return 6
}

func (v *VKControlChannel) GetMaxFileSize() int64 {
	return 199 * 1024 * 1024
}

func (v *VKControlChannel) Stop() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cancel != nil {
		v.cancel()
	}
	return nil
}

var VKControlChannelInfo = ControlChannelInfo{
	Name:        "VK Bot API",
	Description: "VKontakte Group Bot control channel",
	Factory: func(cfg ControlChannelConfig) ControlChannel {
		ch, err := NewVKControlChannel(cfg)
		if err != nil {
			panic(err)
		}
		return ch
	},
}
