package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AskYesNo(question string) (bool, error) {
	fmt.Print(ColorSprint(QUESTION+question+" [y/N]: ", QuestionColor))
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return false, err
	}

	input = strings.TrimSpace(input)
	return strings.EqualFold(input, "y"), nil
}
