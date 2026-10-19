package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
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

func (m *Menu) getChoice(choiceMsg, invalidChoiceMsg string) (int, error) {
	check := func(input string) (bool, error) {
		choice, err := strconv.Atoi(input)

		if err != nil {
			return false, nil
		}
		return choice > 0 && choice <= m.Count(), err
	}

	input, err := GetInputWithCheck(choiceMsg, invalidChoiceMsg, check)

	if err != nil {
		return 0, err
	}

	choice, _ := strconv.Atoi(input)

	return choice, nil

}
func (m *Menu) Run() {
	for {
		ClearConsole()

		m.printGreeting()

		m.printItems()

		index, err := m.getChoice("Index of function: ", "Invalid index. Please try again: ")

		if err != nil {
			ColorPrintln("Failed to get choice: "+err.Error(), ErrorColor)
			return
		}

		fmt.Println()

		selected := m.items[index-1]

		ans := selected.Handler()

		if ans != 0 {
			break
		}

		ColorPrint("\nPress enter to continue... ", InfoColor)
		fmt.Scanln()

	}

}

func GetInputWithCheck(startInputMsg, invalidInputMsg string, check func(string) (bool, error)) (string, error) {
	msg := startInputMsg

	for {
		fmt.Print(msg)
		input, err := bufio.NewReader(os.Stdin).ReadString('\n')

		if err != nil {
			return "", err
		}

		input = strings.TrimSpace(input)

		status, err := check(input)
		if err != nil {
			return "", err
		}

		if status {
			return input, nil
		}

		msg = ColorSprint(invalidInputMsg, ErrorColor)
	}
}
