//go:build windows

package mouse

import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazyDLL("user32.dll")
	procGetCursorPos = user32.NewProc("GetCursorPos")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procClipCursor   = user32.NewProc("ClipCursor")
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

type windowsMouse struct{}

func newMouseController() MouseController {
	return &windowsMouse{}
}

func (m *windowsMouse) GetPosition() (x, y int, err error) {
	var pt struct {
		x int32
		y int32
	}

	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return 0, 0, fmt.Errorf("failed to get cursor position")
	}

	return int(pt.x), int(pt.y), nil
}

func (m *windowsMouse) MoveTo(x, y int) error {
	ret, _, _ := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if ret == 0 {
		return fmt.Errorf("failed to move cursor")
	}
	return nil
}

func (m *windowsMouse) Click(button string) error {
	var down, up uint32
	switch strings.ToLower(button) {
	case "left":
		down, up = 0x0002, 0x0004
	case "right":
		down, up = 0x0008, 0x0010
	case "middle":
		down, up = 0x0020, 0x0040
	default:
		return fmt.Errorf("unknown button: %s", button)
	}

	procMouseEvent.Call(uintptr(down), 0, 0, 0, 0)
	time.Sleep(50 * time.Millisecond)
	procMouseEvent.Call(uintptr(up), 0, 0, 0, 0)

	return nil
}

func (m *windowsMouse) DoubleClick() error {
	if err := m.Click("left"); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	return m.Click("left")
}

func (m *windowsMouse) PressDown() error {
	procMouseEvent.Call(0x0002, 0, 0, 0, 0)
	return nil
}

func (m *windowsMouse) ReleaseUp() error {
	procMouseEvent.Call(0x0004, 0, 0, 0, 0)
	return nil
}

func (m *windowsMouse) BlockMouse(block bool) error {
	if block {
		rect := RECT{0, 0, 1, 1}
		ret, _, _ := procClipCursor.Call(uintptr(unsafe.Pointer(&rect)))
		if ret == 0 {
			return fmt.Errorf("failed to block mouse")
		}
	} else {
		procClipCursor.Call(0)
	}
	return nil
}
