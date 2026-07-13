// agent/internal/controlChannel/telegramControlChannel.go
package controlChannel

import (
	"fmt"
	"strconv"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramControlChannel struct {
	token     string
	bot       *tgbotapi.BotAPI
	running   bool
	mu        sync.Mutex
	commands  map[string]Command
	callbacks map[string]Callback
	updates   tgbotapi.UpdatesChannel
	stopChan  chan struct{}
}

func NewTelegramControlChannel(token string) (*TelegramControlChannel, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	return &TelegramControlChannel{
		token:     token,
		bot:       bot,
		commands:  make(map[string]Command),
		callbacks: make(map[string]Callback),
		stopChan:  make(chan struct{}),
	}, nil
}

func (t *TelegramControlChannel) SendMessage(msg Message) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return fmt.Errorf("channel not running")
	}

	chatID, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID: %s", msg.ChatID)
	}

	tgMsg := tgbotapi.NewMessage(chatID, msg.Text)

	if msg.ReplyMarkup != nil && len(msg.ReplyMarkup.Buttons) > 0 {
		var rows [][]tgbotapi.InlineKeyboardButton

		for _, btn := range msg.ReplyMarkup.Buttons {
			row := []tgbotapi.InlineKeyboardButton{
				tgbotapi.NewInlineKeyboardButtonData(btn.Preview, btn.Name),
			}
			rows = append(rows, row)
		}

		tgMsg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	}

	_, err = t.bot.Send(tgMsg)
	return err
}

func (t *TelegramControlChannel) RegisterCommand(cmd Command) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, exists := t.commands[cmd.Command]; exists {
		return fmt.Errorf("command %s already registered", cmd.Command)
	}

	t.commands[cmd.Command] = cmd
	fmt.Printf("[DEBUG] Telegram: Registered command: %s\n", cmd.Command)
	return nil
}

func (t *TelegramControlChannel) RegisterCallback(cb Callback) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, exists := t.callbacks[cb.Name]; exists {
		return fmt.Errorf("callback %s already registered", cb.Name)
	}

	t.callbacks[cb.Name] = cb
	fmt.Printf("[DEBUG] Telegram: Registered callback: %s\n", cb.Name)
	return nil
}

func (t *TelegramControlChannel) Run() error {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return fmt.Errorf("channel already running")
	}
	t.running = true
	t.mu.Unlock()

	fmt.Printf("[DEBUG] Telegram bot started: @%s\n", t.bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	t.updates = t.bot.GetUpdatesChan(u)

	for {
		select {
		case <-t.stopChan:
			return nil
		case update := <-t.updates:
			if update.CallbackQuery != nil {
				t.handleCallback(update.CallbackQuery)
			}
			if update.Message != nil {
				t.handleMessage(update.Message)
			}
		}
	}
}

func (t *TelegramControlChannel) handleMessage(message *tgbotapi.Message) {
	if message == nil || !message.IsCommand() {
		return
	}

	cmdName := message.Command()
	args := message.CommandArguments()

	chatID := fmt.Sprintf("%d", message.Chat.ID)

	t.mu.Lock()
	cmd, exists := t.commands["/"+cmdName]
	t.mu.Unlock()

	if !exists {
		t.SendMessage(Message{
			ChatID: chatID,
			Text:   fmt.Sprintf("❌ Unknown command: /%s", cmdName),
		})
		return
	}

	go func() {
		argSlice := []string{}
		if args != "" {
			argSlice = append(argSlice, args)
		}

		md := MessageData{
			ChatID:    fmt.Sprintf("%d", message.Chat.ID),
			MessageID: fmt.Sprintf("%d", message.MessageID),
			FromUser:  fmt.Sprintf("%d", message.From.ID),
		}

		if err := cmd.Handler(t, argSlice, md); err != nil {
			fmt.Printf("[ERROR] Telegram command error: %v\n", err)
			t.SendMessage(Message{
				ChatID: chatID,
				Text:   fmt.Sprintf("❌ Error: %v", err),
			})
		}
	}()
}

func (t *TelegramControlChannel) handleCallback(callback *tgbotapi.CallbackQuery) {
	if callback == nil {
		return
	}

	cbName := callback.Data
	chatID := fmt.Sprintf("%d", callback.Message.Chat.ID)

	t.mu.Lock()
	cb, exists := t.callbacks[cbName]
	t.mu.Unlock()

	t.bot.Send(tgbotapi.NewCallback(callback.ID, ""))

	if !exists {
		t.SendMessage(Message{
			ChatID: chatID,
			Text:   fmt.Sprintf("❌ Unknown callback: %s, all callbacks: %v", cbName, t.callbacks),
		})
		fmt.Println(t.callbacks)
		return
	}

	go func() {
		cd := CallbackData{
			Name:      cbName,
			ChatID:    chatID,
			MessageID: fmt.Sprintf("%d", callback.Message.MessageID),
			FromUser:  fmt.Sprintf("%d", callback.From.ID),
		}
		if err := cb.Handler(t, cd); err != nil {
			fmt.Printf("[ERROR] Telegram callback error: %v\n", err)
			t.SendMessage(Message{
				ChatID: chatID,
				Text:   fmt.Sprintf("❌ Error: %v", fmt.Sprintf("Debug. Name: %s, Handler: %v. Error %s", cb.Name, cb.Handler, err.Error())),
			})
		}

	}()
}

func (t *TelegramControlChannel) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return nil
	}

	t.running = false
	close(t.stopChan)
	fmt.Println("[DEBUG] Telegram bot stopped")
	return nil
}

func (t *TelegramControlChannel) IsRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.running
}

var TelegramControlChannelInfo = ControlChannelInfo{
	Name:        "TelegramControlChannel",
	Description: "Telegram Bot API control channel",
	Factory:     TelegramControlChannelFactory,
}

func TelegramControlChannelFactory(token string) ControlChannel {
	ch, err := NewTelegramControlChannel(token)
	if err != nil {
		panic(err)
	}
	return ch
}
