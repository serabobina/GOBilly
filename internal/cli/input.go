package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Shared buffered reader: a fresh bufio.Reader per prompt would discard
// lines it read ahead, losing pasted or piped multi-line input.
var (
	stdinMu     sync.Mutex
	stdinReader = bufio.NewReader(os.Stdin)
)

func readLine() (string, error) {
	stdinMu.Lock()
	defer stdinMu.Unlock()
	input, err := stdinReader.ReadString('\n')
	if err != nil && input == "" {
		return "", err
	}
	return input, nil
}

func AskYesNo(question string) (bool, error) {
	fmt.Print(ColorSprint(QUESTION+question+" [y/N]: ", QuestionColor))
	input, err := readLine()
	if err != nil {
		return false, err
	}

	input = strings.TrimSpace(input)
	return strings.EqualFold(input, "y"), nil
}
