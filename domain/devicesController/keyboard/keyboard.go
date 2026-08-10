package keyboard

type KeyboardController interface {
	PressKeyCombination(keys string) error
	TypeText(text string) error
	BlockKeyboard(block bool) error
}

func New() KeyboardController {
	return newKeyboardController()
}
