//go:build ignore

package controlChannel

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

const DebugChatID = "9999"

type DebugControlChannel struct {
	token        string
	running      bool
	mu           sync.Mutex
	commands     map[string]Command
	callbacks    map[string]Callback
	lastKeyboard *ReplyMarkup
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

	fmt.Printf("\n[BILLY] %s\n", msg.Text)

	if msg.ReplyMarkup != nil && len(msg.ReplyMarkup.Buttons) > 0 {
		d.lastKeyboard = msg.ReplyMarkup
		for i, btn := range msg.ReplyMarkup.Buttons {
			fmt.Printf("%d) %s\n", i+1, btn.Preview)
		}
	}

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

func (d *DebugControlChannel) RegisterCallback(c Callback) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.callbacks[c.Name]; exists {
		return fmt.Errorf("callback %s already registered", c.Name)
	}

	d.callbacks[c.Name] = c

	fmt.Printf("[DEBUG] Registered callback: %s -> %p\n", c.Name, c.Handler)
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
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {

			continue
		}

		//if num, err := strconv.Atoi(input); err == nil && num > 0 {
		//var btn Button
		//d.mu.Lock()
		//if d.lastKeyboard != nil && num-1 < len(d.lastKeyboard.Buttons) {
		//	btn = d.lastKeyboard.Buttons[num-1]
		//} else {
		//	d.mu.Unlock()
		//	fmt.Printf("[DEBUG] Invalid button number: %d\n", num)
		//	continue
		//}
		d.mu.Unlock()

		//if btn.Handler != nil {
		//	if err := btn.Handler(d, CallbackData{
		//		Name:   btn.Name,
		//		ChatID: DebugChatID,
		//	}); err != nil {
		//		fmt.Printf("[ERROR] %v\n", err)
		//	}
		//} else {
		//	fmt.Printf("[DEBUG] No handler for button: %s\n", btn.Name)
		//}
		//	continue
		//}

		if strings.HasPrefix(input, "/") {
			parts := strings.Fields(input)
			cmdName := parts[0]
			args := parts[1:]

			d.mu.Lock()
			cmd, exists := d.commands[cmdName]
			d.mu.Unlock()

			if exists {
				md := CommandData{
					ChatID:    DebugChatID,
					MessageID: DebugChatID,
					FromUser:  DebugChatID,
				}
				if err := cmd.Handler(d, args, md); err != nil {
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
	return &DebugControlChannel{token: token, commands: make(map[string]Command), callbacks: make(map[string]Callback)}
}

func DebugControlChannelFactory(token string) ControlChannel {
	return NewDebugControlChannel(token)
}
