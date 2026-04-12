package cli

import (
	"fmt"
	"strconv"
)

type MenuItem struct {
	Name    string
	Handler func() int
}

type Menu struct {
	items    []*MenuItem
	greeting string
	title    string
}

func NewMenu(greeting, title string) *Menu {
	return &Menu{items: []*MenuItem{}, greeting: greeting, title: title}
}

func (m *Menu) Add(item *MenuItem) {
	m.items = append(m.items, item)
}

func (m *Menu) Clear() {
	m.items = []*MenuItem{}
}

func (m *Menu) Count() int {
	return len(m.items)
}

func (m *Menu) printGreeting() {
	Greeting(m.greeting)
}

func (m *Menu) printItems() {
	for i, item := range m.items {
		ColorPrintf("%d) ", CyanColor, i+1)
		ColorPrintf("%s\n", WhiteColor, item.Name)
	}
}

func (m *Menu) getChoice(choiceMsg, invalidChoiceMsg string) int {
	var input string
	msg := ColorSprint(choiceMsg, QuestionColor)

	for {
		fmt.Print(msg)
		fmt.Scanln(&input)

		choice, err := strconv.Atoi(input)

		if err == nil && choice > 0 && choice <= m.Count() {
			return choice - 1
		}

		msg = ColorSprint(invalidChoiceMsg, ErrorColor)

	}
}
func (m *Menu) Run() {
	for {
		ClearConsole()

		m.printGreeting()

		m.printItems()

		index := m.getChoice(MsgPromptChoice, MsgInvalidChoice)

		fmt.Println()

		selected := m.items[index]

		ans := selected.Handler()

		if ans != 0 {
			break
		}

		ColorPrint(MsgPressEnter, InfoColor)
		fmt.Scanln()

	}

}
