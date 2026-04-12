package cli

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/fatih/color"
)

var (
	CyanColor   = color.New(color.FgCyan)
	RedColor    = color.New(color.FgRed)
	GreenColor  = color.New(color.FgGreen)
	YellowColor = color.New(color.FgYellow)
	WhiteColor  = color.New(color.FgWhite)
	BoldColor   = color.New(color.Bold)
)

func ColorSprint(msg string, c *color.Color) string {
	return c.Sprint(msg)
}

func ColorSprintf(format string, c *color.Color, args ...interface{}) string {
	return c.Sprintf(format, args...)
}

func ColorPrintf(format string, c *color.Color, args ...interface{}) {
	c.Printf(format, args...)
}

func ColorPrint(msg string, c *color.Color) {
	c.Print(msg)
}

func ColorPrintln(msg string, c *color.Color) {
	c.Println(msg)
}

var (
	InfoColor     = color.New(color.FgCyan)
	ErrorColor    = color.New(color.FgRed)
	SuccessColor  = color.New(color.FgGreen)
	QuestionColor = color.New(color.FgYellow)
	GreetingColor = color.New(color.FgCyan)

	Info     = InfoColor.PrintlnFunc()
	Error    = ErrorColor.PrintlnFunc()
	Success  = SuccessColor.PrintlnFunc()
	Question = QuestionColor.PrintlnFunc()
	Greeting = GreetingColor.PrintlnFunc()
)

const (
	INFO     = "[*] "
	ERROR    = "[!] "
	SUCCESS  = "[+] "
	QUESTION = "[?] "
)

func InfoPrefix(msg string) {
	InfoColor.Print(INFO + msg + "\n")
}

func ErrorPrefix(msg string) {
	ErrorColor.Print(ERROR + msg + "\n")
}

func SuccessPrefix(msg string) {
	SuccessColor.Print(SUCCESS + msg + "\n")
}

func QuestionPrefix(msg string) {
	QuestionColor.Print(QUESTION + msg)
}

func ClearConsole() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		print("\033[2J\033[H")
	}
}

func ClearLine() {
	fmt.Print("\r\033[K")
}
