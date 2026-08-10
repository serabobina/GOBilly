//go:build windows

package keyboard

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32        = windows.NewLazyDLL("user32.dll")
	procSendInput = user32.NewProc("SendInput")
	procVkKeyScan = user32.NewProc("VkKeyScanW")
)

type windowsKeyboard struct{}

func newKeyboardController() KeyboardController {
	return &windowsKeyboard{}
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type INPUT struct {
	Type uint32
	Ki   KEYBDINPUT
	_    uint64
}

func sendKey(vk uint16, up bool) error {
	var flags uint32
	if up {
		flags = 0x0002
	}
	input := INPUT{
		Type: 1,
		Ki: KEYBDINPUT{
			WVk:     vk,
			DwFlags: flags,
		},
	}
	ret, _, _ := procSendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
	if ret == 0 {
		return fmt.Errorf("SendInput failed")
	}
	return nil
}

func (k *windowsKeyboard) PressKeyCombination(keys string) error {
	keyParts := strings.Split(keys, "+")
	var vks []uint16

	for _, key := range keyParts {
		vk := getWindowsVK(key)
		vks = append(vks, vk)
		sendKey(vk, false)
	}

	for i := len(vks) - 1; i >= 0; i-- {
		sendKey(vks[i], true)
	}

	return nil
}

func (k *windowsKeyboard) TypeText(text string) error {
	for _, char := range text {
		ret, _, _ := procVkKeyScan.Call(uintptr(char))
		vk := uint16(ret & 0xFF)
		sendKey(vk, false)
		sendKey(vk, true)
	}
	return nil
}

func (k *windowsKeyboard) BlockKeyboard(block bool) error {
	return fmt.Errorf("keyboard blocking on windows without admin privileges is not supported")
}

func getWindowsVK(key string) uint16 {
	keyMap := map[string]uint16{
		"ctrl": 0x11, "control": 0x11, "alt": 0x12, "shift": 0x10, "win": 0x5B,
		"enter": 0x0D, "esc": 0x1B, "tab": 0x09, "space": 0x20, "backspace": 0x08,
		"del": 0x2E, "ins": 0x2D, "home": 0x24, "end": 0x23, "up": 0x26, "down": 0x28,
		"left": 0x25, "right": 0x27,
	}
	if val, ok := keyMap[strings.ToLower(key)]; ok {
		return val
	}
	if len(key) == 1 {
		ret, _, _ := procVkKeyScan.Call(uintptr(key[0]))
		return uint16(ret & 0xFF)
	}
	return 0
}
