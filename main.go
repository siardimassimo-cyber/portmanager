package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/charmbracelet/bubbletea"
)

type (
	tickMsg     struct{}
	processMsg  struct {
		processes []Process
	}
)

const (
	tickInterval = 2
)

func main() {
	var port int
	var processName string
	var killMode bool
	var killPort int

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-p", "--port":
			if i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err == nil {
					port = p
				}
				i++
			}
		case "-n", "--name":
			if i+1 < len(args) {
				processName = args[i+1]
				i++
			}
		case "-k", "--kill":
			killMode = true
			if i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err == nil {
					killPort = p
				}
				i++
			}
		}
	}

	if killMode && killPort > 0 {
		if err := KillProcessOnPort(killPort); err != nil {
			fmt.Printf("Error killing process on port %d: %v\n", killPort, err)
			os.Exit(1)
		}
		fmt.Printf("Process on port %d killed successfully\n", killPort)
		os.Exit(0)
	}

	model := initialModel(port, processName)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
