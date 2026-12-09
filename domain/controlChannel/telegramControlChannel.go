package controlChannel

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramControlChannel struct {
	token   string
	bot     *tgbotapi.BotAPI
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	running bool
}

func NewTelegramControlChannel(cfg ControlChannelConfig) (*TelegramControlChannel, error) {
	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	if cfg.ProxyURL != "" {
		proxyURL, err := url.Parse(cfg.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy url: %w", err)
		}
		client.Transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
	}

	bot, err := tgbotapi.NewBotAPIWithClient(cfg.Token, tgbotapi.APIEndpoint, client)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	return &TelegramControlChannel{
		token: cfg.Token,
		bot:   bot,
	}, nil
}

func (t *TelegramControlChannel) SendMessage(msg Message) error {
	_, err := t.SendMessageWithResult(msg)
	return err
}

func (t *TelegramControlChannel) SendMessageWithResult(msg Message) (MessageResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return MessageResult{}, fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	const maxLen = 4096
	parts := splitMessageParts(msg.Text, maxLen, !msg.WithoutHTML)

	var msgRes tgbotapi.Message
	for i, part := range parts {
		tgMsg := tgbotapi.NewMessage(chatID, part)

		if !msg.WithoutHTML {
			tgMsg.ParseMode = "HTML"
		}

		if i == len(parts)-1 {
			if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
				tgMsg.ReplyMarkup = keyboard
			}
		}

		msgRes, err = t.bot.Send(tgMsg)
		if err != nil {
			return MessageResult{}, err
		}
	}

	messageResult := MessageResult{
		MessageID: fmt.Sprintf("%d", msgRes.MessageID),
	}

	return messageResult, nil
}

func (t *TelegramControlChannel) EditMessage(msgID string, msg Message) error {
	chatID, err := strconv.Atoi(msg.ChatID)
	if err != nil {
		return err
	}
	messageID, err := strconv.Atoi(msgID)
	if err != nil {
		return err
	}

	editMsg := tgbotapi.NewEditMessageText(int64(chatID), messageID, msg.Text)
	editMsg.ParseMode = "HTML"

	if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
		editMsg.ReplyMarkup = keyboard
	} else {
		emptyKeyboard := tgbotapi.NewInlineKeyboardMarkup()
		editMsg.ReplyMarkup = &emptyKeyboard
	}

	_, err = t.bot.Send(editMsg)
	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return nil
		}
		return err
	}
	return nil
}

func (t *TelegramControlChannel) DeleteMessage(msgID string, chatID string) error {
	chatId, err := strconv.Atoi(chatID)
	if err != nil {
		return err
	}
	messageID, err := strconv.Atoi(msgID)
	if err != nil {
		return err
	}

	deleteMsg := tgbotapi.NewDeleteMessage(int64(chatId), messageID)

	if _, err := t.bot.Request(deleteMsg); err != nil {
		return err
	}
	return nil
}

func buildInlineKeyboardMarkup(markup *ReplyMarkup) *tgbotapi.InlineKeyboardMarkup {
	if markup == nil {
		return nil
	}

	var tgRows [][]tgbotapi.InlineKeyboardButton

	if len(markup.Rows) > 0 {
		for _, row := range markup.Rows {
			var tgRow []tgbotapi.InlineKeyboardButton
			for _, btn := range row {
				tgRow = append(tgRow, tgbotapi.NewInlineKeyboardButtonData(btn.Preview, btn.Name))
			}
			tgRows = append(tgRows, tgRow)
		}
	} else if len(markup.Buttons) > 0 {
		for _, btn := range markup.Buttons {
			tgRows = append(tgRows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(btn.Preview, btn.Name),
			))
		}
	} else {
		return nil
	}

	keyboard := tgbotapi.NewInlineKeyboardMarkup(tgRows...)
	return &keyboard
}

func (t *TelegramControlChannel) SendDocument(msg MediaMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	var fileRequest tgbotapi.RequestFileData
	if len(msg.FileBytes) > 0 {
		fileRequest = tgbotapi.FileBytes{
			Name:  msg.FileName,
			Bytes: msg.FileBytes,
		}
	} else {
		fileRequest = tgbotapi.FilePath(msg.FilePath)
	}

	doc := tgbotapi.NewDocument(chatID, fileRequest)
	doc.Caption = msg.Caption
	doc.ParseMode = "HTML"

	if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
		doc.ReplyMarkup = keyboard
	}

	_, err = t.bot.Send(doc)
	return err
}

func (t *TelegramControlChannel) SendVideo(msg MediaMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	var fileRequest tgbotapi.RequestFileData
	if len(msg.FileBytes) > 0 {
		fileRequest = tgbotapi.FileBytes{
			Name:  msg.FileName,
			Bytes: msg.FileBytes,
		}
	} else {
		fileRequest = tgbotapi.FilePath(msg.FilePath)
	}

	video := tgbotapi.NewVideo(chatID, fileRequest)
	video.Caption = msg.Caption
	video.ParseMode = "HTML"

	if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
		video.ReplyMarkup = keyboard
	}

	_, err = t.bot.Send(video)
	return err
}

func (t *TelegramControlChannel) SendAudio(msg MediaMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	var fileRequest tgbotapi.RequestFileData
	if len(msg.FileBytes) > 0 {
		fileRequest = tgbotapi.FileBytes{
			Name:  msg.FileName,
			Bytes: msg.FileBytes,
		}
	} else {
		fileRequest = tgbotapi.FilePath(msg.FilePath)
	}

	audio := tgbotapi.NewAudio(chatID, fileRequest)
	audio.Caption = msg.Caption
	audio.ParseMode = "HTML"

	if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
		audio.ReplyMarkup = keyboard
	}

	_, err = t.bot.Send(audio)
	return err
}

func (t *TelegramControlChannel) SendPhoto(msg MediaMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	var fileRequest tgbotapi.RequestFileData
	if len(msg.FileBytes) > 0 {
		fileRequest = tgbotapi.FileBytes{
			Name:  msg.FileName,
			Bytes: msg.FileBytes,
		}
	} else {
		fileRequest = tgbotapi.FilePath(msg.FilePath)
	}

	photo := tgbotapi.NewPhoto(chatID, fileRequest)
	photo.Caption = msg.Caption
	photo.ParseMode = "HTML"

	if keyboard := buildInlineKeyboardMarkup(msg.ReplyMarkup); keyboard != nil {
		photo.ReplyMarkup = keyboard
	}

	_, err = t.bot.Send(photo)
	return err
}

func (t *TelegramControlChannel) GetFileBytes(fileID string) ([]byte, error) {
	fileURL, err := t.bot.GetFileDirectURL(fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get file url: %w", err)
	}

	req, err := http.NewRequest("GET", fileURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := t.bot.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code on download: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (t *TelegramControlChannel) GetFileToPath(fileID string, dstPath string) error {
	fileURL, err := t.bot.GetFileDirectURL(fileID)
	if err != nil {
		return fmt.Errorf("failed to get file url: %w", err)
	}

	req, err := http.NewRequest("GET", fileURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := t.bot.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status code on download: %d", resp.StatusCode)
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("failed to stream file to disk: %w", err)
	}

	return nil
}

func (t *TelegramControlChannel) Run(ctx context.Context, callbackDataChan CallbackDataChan, commandDataChan CommandDataChan, textDataChan TextDataChan, fileDataChan FileDataChan) error {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return fmt.Errorf("telegram control channel is already running")
	}
	t.ctx, t.cancel = context.WithCancel(ctx)
	t.running = true
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		t.running = false
		t.mu.Unlock()

		t.bot.StopReceivingUpdates()
		close(callbackDataChan)
		close(commandDataChan)
		close(textDataChan)
		close(fileDataChan)
	}()

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := t.bot.GetUpdatesChan(u)

	for {
		select {
		case <-t.ctx.Done():
			return nil

		case update, ok := <-updates:
			if !ok {
				return fmt.Errorf("telegram updates channel closed unexpectedly")
			}

			if update.CallbackQuery != nil {
				t.handleCallback(update.CallbackQuery, callbackDataChan)
			}
			if update.Message != nil {
				t.handleMessage(update.Message, commandDataChan, textDataChan, fileDataChan)
			}
		}
	}
}

func (t *TelegramControlChannel) handleMessage(message *tgbotapi.Message, commandDataChan CommandDataChan, textDataChan TextDataChan, fileDataChan FileDataChan) {
	if message == nil {
		return
	}

	if message.Document != nil {
		fd := FileData{
			FileID:    message.Document.FileID,
			FileName:  message.Document.FileName,
			FileSize:  message.Document.FileSize,
			ChatID:    fmt.Sprintf("%d", message.Chat.ID),
			MessageID: fmt.Sprintf("%d", message.MessageID),
			FromUser:  fmt.Sprintf("%d", message.From.ID),
		}
		select {
		case <-t.ctx.Done():
			return
		case fileDataChan <- fd:
			return
		}
	}

	if message.IsCommand() {
		cd := CommandData{
			Name:      message.Command(),
			Args:      message.CommandArguments(),
			ChatID:    fmt.Sprintf("%d", message.Chat.ID),
			MessageID: fmt.Sprintf("%d", message.MessageID),
			FromUser:  fmt.Sprintf("%d", message.From.ID),
			Raw:       message.Text,
		}

		select {
		case <-t.ctx.Done():
			return
		case commandDataChan <- cd:
		}
	} else {

		td := TextData{
			Text:      message.Text,
			ChatID:    fmt.Sprintf("%d", message.Chat.ID),
			MessageID: fmt.Sprintf("%d", message.MessageID),
			FromUser:  fmt.Sprintf("%d", message.From.ID),
		}

		select {
		case <-t.ctx.Done():
			return
		case textDataChan <- td:
		}
	}
}

func (t *TelegramControlChannel) handleCallback(callback *tgbotapi.CallbackQuery, callbackDataChan CallbackDataChan) {
	if callback == nil {
		return
	}

	// Message is nil for messages older than Telegram's retention (and for
	// inaccessible messages after a bot restart); dereferencing it would
	// panic the whole Run goroutine.
	if callback.Message == nil {
		_, _ = t.bot.Request(tgbotapi.NewCallback(callback.ID, ""))
		return
	}

	cd := CallbackData{
		Name:      callback.Data,
		ChatID:    fmt.Sprintf("%d", callback.Message.Chat.ID),
		MessageID: fmt.Sprintf("%d", callback.Message.MessageID),
		FromUser:  fmt.Sprintf("%d", callback.From.ID),
	}

	_, _ = t.bot.Request(tgbotapi.NewCallback(callback.ID, ""))

	select {
	case <-t.ctx.Done():
		return
	case callbackDataChan <- cd:
	}
}

func (t *TelegramControlChannel) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.cancel != nil {
		t.cancel()
	}

	return nil
}

func (t *TelegramControlChannel) GetPaginationLimit() int {
	return 10
}

func (t *TelegramControlChannel) GetMaxFileSize() int64 {
	return 49 * 1024 * 1024
}

var TelegramControlChannelInfo = ControlChannelInfo{
	Name:        "Telegram Bot API",
	Description: "Telegram Bot API control channel",
	Factory:     TelegramControlChannelFactory,
}

func TelegramControlChannelFactory(cfg ControlChannelConfig) ControlChannel {
	ch, err := NewTelegramControlChannel(cfg)
	if err != nil {
		panic(err)
	}
	return ch
}

type openTag struct {
	name string
	full string
}

func splitMessageParts(text string, limit int, html bool) []string {
	if !html {
		return splitTextRunes(text, limit)
	}

	runes := []rune(text)
	unsafe := make([]bool, len(runes))
	inTag := false
	entStart := -1
	// splitOK[i] marks a rune where cutting BETWEEN parts is allowed even
	// though the rune itself sits inside an entity region — after a closed
	// entity. Without it, dense "&amp;&amp;..." text leaves no safe cut
	// point for the whole part and the boundary backs off to 1-rune parts.
	splitOK := make([]bool, len(runes))
	for i, r := range runes {
		switch {
		case inTag:
			unsafe[i] = true
			if r == '>' {
				inTag = false
				splitOK[i] = true
			}
		case entStart >= 0:
			unsafe[i] = true
			if r == ';' {
				entStart = -1
				splitOK[i] = true
			} else if !isEntityBodyRune(r) || i-entStart > 10 {
				// Not an entity after all: un-mark the run and re-scan this
				// rune so a following '<' or '&' starts a new region.
				for j := entStart + 1; j <= i; j++ {
					unsafe[j] = false
				}
				entStart = -1
				if r == '<' {
					inTag = true
					unsafe[i] = true
				} else if r == '&' && isEntityBodyStart(runes, i) {
					entStart = i
					unsafe[i] = true
				}
			}
		case r == '<':
			inTag = true
			unsafe[i] = true
		case r == '&' && isEntityBodyStart(runes, i):
			// Only enter entity mode for plausible entities (&#12; &amp;);
			// a bare '&' in "a=1&b=2" must stay splittable, otherwise the
			// split loop backs off to 1-rune parts and floods the API.
			entStart = i
			unsafe[i] = true
		}
	}

	var parts []string
	start := 0
	var stack []openTag

	for start < len(runes) {
		reopen := reopenTags(stack)
		budget := limit - len([]rune(reopen))
		if budget < 1 {
			budget = 1
		}
		if len(runes)-start <= budget {
			parts = append(parts, reopen+string(runes[start:]))
			break
		}

		c := start + budget
		for c > start+1 && unsafe[c-1] && !splitOK[c-1] {
			c--
		}

		chunk := runes[start:c]
		closure, next := closeOpenTags(chunk, stack)
		for len([]rune(reopen))+len(chunk)+len([]rune(closure)) > limit && c > start+1 {
			c--
			for c > start+1 && unsafe[c-1] && !splitOK[c-1] {
				c--
			}
			chunk = runes[start:c]
			closure, next = closeOpenTags(chunk, stack)
		}

		parts = append(parts, reopen+string(chunk)+closure)
		stack = next
		start = c
	}

	if len(parts) == 0 {
		parts = append(parts, text)
	}
	return parts
}

func isEntityBodyStart(runes []rune, i int) bool {
	if i+1 >= len(runes) {
		return false
	}
	return isEntityBodyRune(runes[i+1])
}

func isEntityBodyRune(r rune) bool {
	return r == '#' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func closeOpenTags(chunk []rune, stack []openTag) (string, []openTag) {
	working := append([]openTag(nil), stack...)
	i := 0
	for i < len(chunk) {
		if chunk[i] != '<' {
			i++
			continue
		}
		j := i + 1
		for j < len(chunk) && chunk[j] != '>' {
			j++
		}
		if j >= len(chunk) {
			break
		}
		tag := string(chunk[i : j+1])
		name := tagName(tag)
		if name != "" {
			if strings.HasPrefix(tag, "</") {
				for k := len(working) - 1; k >= 0; k-- {
					if working[k].name == name {
						working = append(working[:k], working[k+1:]...)
						break
					}
				}
			} else if !strings.HasSuffix(tag, "/>") {
				working = append(working, openTag{name: name, full: tag})
			}
		}
		i = j + 1
	}

	var b strings.Builder
	for k := len(working) - 1; k >= 0; k-- {
		b.WriteString("</")
		b.WriteString(working[k].name)
		b.WriteString(">")
	}
	return b.String(), working
}

func reopenTags(stack []openTag) string {
	var b strings.Builder
	for _, t := range stack {
		b.WriteString(t.full)
	}
	return b.String()
}

func tagName(tag string) string {
	s := strings.TrimPrefix(tag, "</")
	s = strings.TrimPrefix(s, "<")
	s = strings.TrimSuffix(s, "/>")
	s = strings.TrimSuffix(s, ">")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	name := s
	for i, r := range s {
		if r == ' ' || r == '\t' || r == '\n' {
			name = s[:i]
			break
		}
	}
	return strings.ToLower(name)
}
