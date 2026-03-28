package main

import (
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
)

type Process struct {
	PID     int
	Name    string
	Ports   []string
	Command string
}

type model struct {
	processes    []Process
	filtered     []Process
	filterPort   int
	filterName   string
	selected     int
	cursor       int
	loading      bool
	error        string
	status       string
	searchMode   bool
	searchQuery  string
	width, height int
}

func initialModel(port int, name string) model {
	return model{
		filterPort: port,
		filterName: name,
		loading:    true,
		cursor:     0,
		selected:   -1,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		loadProcesses(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*tickInterval, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

func loadProcesses() tea.Cmd {
	return func() tea.Msg {
		processes, err := getProcesses()
		if err != nil {
			return fmt.Errorf("error loading processes: %w", err)
		}
		return processMsg{processes: processes}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.searchMode {
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "enter":
				m.searchMode = false
				m.cursor = 0
			case "escape":
				m.searchMode = false
				m.searchQuery = ""
			case "backspace":
				if len(m.searchQuery) > 0 {
					m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
					if len(m.searchQuery) == 0 {
						m.searchMode = false
					}
					m.applyFilters()
				}
			default:
				if len(msg.String()) == 1 {
					m.searchQuery += msg.String()
					m.applyFilters()
				}
			}
		} else {
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "/":
				m.searchMode = true
				m.searchQuery = ""
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.filtered)-1 {
					m.cursor++
				}
			case "enter":
				if len(m.filtered) > 0 && m.cursor >= 0 && m.cursor < len(m.filtered) {
					m.selected = m.cursor
				}
			case "x", "X":
				if len(m.filtered) > 0 && m.cursor >= 0 && m.cursor < len(m.filtered) {
					proc := m.filtered[m.cursor]
					err := killProcess(proc.PID)
					if err != nil {
						m.error = fmt.Sprintf("Failed to kill process: %v", err)
					} else {
						m.status = fmt.Sprintf("Killed process: %s (PID: %d)", proc.Name, proc.PID)
						cmd = loadProcesses()
					}
				}
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tickMsg:
		cmd = loadProcesses()
	case processMsg:
		m.processes = msg.processes
		m.loading = false
		m.applyFilters()
	case error:
		m.error = msg.Error()
		m.loading = false
	}

	return m, cmd
}

func (m *model) applyFilters() {
	m.filtered = make([]Process, 0, len(m.processes))

	for _, proc := range m.processes {
		if m.filterPort > 0 {
			hasPort := false
			for _, port := range proc.Ports {
				p, err := strconv.Atoi(port)
				if err == nil && p == m.filterPort {
					hasPort = true
					break
				}
			}
			if !hasPort {
				continue
			}
		}

		if m.filterName != "" {
			if !strings.Contains(strings.ToLower(proc.Name), strings.ToLower(m.filterName)) &&
				!strings.Contains(strings.ToLower(proc.Command), strings.ToLower(m.filterName)) {
				continue
			}
		}

		if m.searchQuery != "" {
			query := strings.ToLower(m.searchQuery)
			pidStr := strconv.Itoa(proc.PID)
			portsStr := strings.Join(proc.Ports, " ")
			if !strings.Contains(strings.ToLower(proc.Name), query) &&
				!strings.Contains(strings.ToLower(proc.Command), query) &&
				!strings.Contains(pidStr, query) &&
				!strings.Contains(portsStr, query) {
				continue
			}
		}

		m.filtered = append(m.filtered, proc)
	}

	sort.Slice(m.filtered, func(i, j int) bool {
		return m.filtered[i].PID < m.filtered[j].PID
	})

	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m model) View() string {
	if m.loading {
		return "Loading processes...\n"
	}

	if m.error != "" {
		return fmt.Sprintf("Error: %s\n", m.error)
	}

	var sb strings.Builder

	sb.WriteString(headerStyle.Render("PortManager - Process & Port Monitor"))
	sb.WriteString("\n\n")

	if m.status != "" {
		sb.WriteString(successStyle.Render(m.status))
		sb.WriteString("\n\n")
		m.status = ""
	}

	if m.filterPort > 0 || m.filterName != "" {
		sb.WriteString(subtitleStyle.Render("Filters: "))
		if m.filterPort > 0 {
			sb.WriteString(highlightStyle.Render(fmt.Sprintf("Port: %d", m.filterPort)))
		}
		if m.filterPort > 0 && m.filterName != "" {
			sb.WriteString(" | ")
		}
		if m.filterName != "" {
			sb.WriteString(highlightStyle.Render(fmt.Sprintf("Name: %s", m.filterName)))
		}
		sb.WriteString("\n\n")
	}

	if m.searchMode {
		sb.WriteString(subtitleStyle.Render("Search: /"))
		sb.WriteString(highlightStyle.Render(m.searchQuery + "_"))
		sb.WriteString("\n\n")
	}

	if len(m.filtered) == 0 {
		sb.WriteString(dimStyle.Render("No processes found matching criteria.\n"))
		sb.WriteString(helpStyle.Render("\nPress q to quit"))
		return sb.String()
	}

	maxWidth := m.width - 20
	if maxWidth < 40 {
		maxWidth = 40
	}

	cmdMaxWidth := maxWidth - 60
	if cmdMaxWidth < 3 {
		cmdMaxWidth = 3
	}

	availableHeight := m.height - 10
	if availableHeight < 5 {
		availableHeight = 5
	}

	// Column header
	sb.WriteString(columnHeaderStyle.Render(fmt.Sprintf("%-10s  %-20s  %5s  %s",
		"PORTS",
		"NAME",
		"PID",
		"COMMAND",
	)))
	sb.WriteString("\n\n")

	startIdx := 0
	if len(m.filtered) > availableHeight && m.cursor >= availableHeight {
		startIdx = m.cursor - availableHeight + 1
	}

	endIdx := startIdx + availableHeight
	if endIdx > len(m.filtered) {
		endIdx = len(m.filtered)
	}

	for i := startIdx; i < endIdx; i++ {
		proc := m.filtered[i]
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}

		portStr := strings.Join(proc.Ports, ", ")
		if portStr == "" {
			portStr = "-"
		}

		name := proc.Name
		if len(name) > 20 {
			name = name[:17] + "..."
		}

		line := fmt.Sprintf("%s %-10s  %-20s  %5d  %s",
			cursor,
			portStr,
			name,
			proc.PID,
			truncateString(proc.Command, cmdMaxWidth),
		)

		if i == m.cursor {
			sb.WriteString(selectedStyle.Render(line))
		} else {
			sb.WriteString(normalStyle.Render(line))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(helpStyle.Render("Controls: / search | ↑/k up | ↓/j down | Enter select | x kill | q quit"))

	return sb.String()
}

func truncateString(s string, maxLen int) string {
	if maxLen < 3 {
		return s
	}
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func killProcess(pid int) error {
	cmd := exec.Command("kill", "-9", strconv.Itoa(pid))
	return cmd.Run()
}
