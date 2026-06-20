package controlChannel

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

const DebugChatID = "9999"

type DebugControlChannel struct {
	token     string
	running   bool
	mu        sync.Mutex
	commands  map[string]Command
	callbacks map[string]Button
}

func (d *DebugControlChannel) SendMessage(msg Message) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.running {
		return fmt.Errorf("channel not running")
	}

	if msg.ChatID == "" {
		return fmt.Errorf("chat Id is required")
	}

	if msg.ChatID != DebugChatID {
		return fmt.Errorf("invalid chat ID: %s (debug only supports %s)", msg.ChatID, DebugChatID)
	}

	fmt.Printf("\n[BILLY] %s\n", msg.Text)

	if msg.ReplyMarkup != nil && len(msg.ReplyMarkup.Buttons) > 0 {
		for i, btn := range msg.ReplyMarkup.Buttons {
			fmt.Printf("%d) %s\n", i+1, btn.Preview)
		}
	}

	fmt.Print("\n> ")

	return nil
}

func (d *DebugControlChannel) RegisterCommand(c Command) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.commands[c.Command]; exists {
		return fmt.Errorf("command %s already registered", c.Command)
	}

	d.commands[c.Command] = c
	fmt.Printf("[DEBUG] Registered command: %s\n", c.Command)

	return nil
}

func (d *DebugControlChannel) RegisterCallback(b Button) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.callbacks[b.Name]; exists {
		return fmt.Errorf("callback %s already registered", b.Name)
	}

	d.callbacks[b.Name] = b

	fmt.Printf("[DEBUG] Registered callback: %s (%s) -> %p\n", b.Name, b.Preview, b.Handler)
	return nil
}

func (d *DebugControlChannel) Run() error {
	d.mu.Lock()

	if d.running {
		d.mu.Unlock()
		return fmt.Errorf("channel already running")
	}
	d.running = true
	d.mu.Unlock()

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("\n[DEBUG] Control channel started. Type /help for commands.")
	fmt.Println("Type numbers to press buttons. If you want to write command, write /command.")

	for d.running {
		fmt.Println("\n> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {

			continue
		}

		if num, err := strconv.Atoi(input); err == nil && num > 0 {
			fmt.Printf("[DEBUG] Button %d pressed\n", num) // Здесь допишем потом вызов этой функции
			continue
		}

		if strings.HasPrefix(input, "/") {
			parts := strings.Fields(input)
			cmdName := parts[0]
			args := parts[1:]

			d.mu.Lock()
			cmd, exists := d.commands[cmdName]
			d.mu.Unlock()

			if exists {
				if err := cmd.Handler(args, DebugChatID); err != nil {
					fmt.Printf("[ERROR] %v\n", err)
				}
			} else {
				fmt.Printf("[DEBUG] Unknown command: %s (type /help for list)\n", cmdName)
			}

			continue
		}
		if input == "exit" || input == "quit" {
			d.Stop()
			continue
		}

		fmt.Printf("[DEBUG] Unknown input. Type /help for commands or number for button.\n")

	}

	return nil

}

func (d *DebugControlChannel) Stop() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.running {
		return nil
	}

	d.running = false

	fmt.Println("\n[DEBUG] Control channel stopped")
	return nil
}

func (d *DebugControlChannel) IsRunning() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.running
}

var DebugControlChannelInfo = ControlChannelInfo{
	Name:        "DebugControlChannel",
	Description: "Local control channel (for debug)",
	Factory:     DebugControlChannelFactory,
}

func NewDebugControlChannel(token string) *DebugControlChannel {
	return &DebugControlChannel{token: token, commands: make(map[string]Command), callbacks: make(map[string]Button)}
}

func DebugControlChannelFactory(token string) ControlChannel {
	return NewDebugControlChannel(token)
}
