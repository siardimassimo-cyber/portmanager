package main

import "github.com/charmbracelet/lipgloss"

var (
	headerStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#86BBD8"))
	subtitleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#33658A"))
	columnHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#2B4C7E"))
	normalStyle      = lipgloss.NewStyle()
	selectedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#F29E4C")).Bold(true)
	highlightStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F26419")).Bold(true)
	helpStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#7A7A7A"))
	dimStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	successStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#4CAF50")).Bold(true)
)
