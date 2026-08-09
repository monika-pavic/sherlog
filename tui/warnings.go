package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func scoreWarningBanner(score int, width int) string {
	label := scoreWarningLabel(score)
	if width <= len([]rune(label))+2 {
		return riskStyle(score, false).Bold(true).Render(truncate(label, width))
	}

	dashCount := width - len([]rune(label)) - 2
	left := dashCount / 2
	right := dashCount - left
	line := strings.Repeat("-", left) + " " + label + " " + strings.Repeat("-", right)
	return riskStyle(score, false).Bold(true).Render(line)
}

func scoreWarningLabel(score int) string {
	switch {
	case score < 10:
		return "No Findings"
	case score < 33:
		return "Low Findings"
	case score < 67:
		return "Moderate Findings"
	case score < 90:
		return "High Findings"
	default:
		return "Critical Findings"
	}
}

func processRiskBar(score int, width int, selected bool) string {
	score = clamp(score, 0, 100)
	filled := score * width / 100
	bar := "[" + strings.Repeat("=", filled) + strings.Repeat("-", width-filled) + "]"
	return riskStyle(score, selected).Render(bar)
}

func riskStyle(score int, selected bool) lipgloss.Style {
	style := lipgloss.NewStyle()
	switch {
	case score < 10:
		style = style.Foreground(lipgloss.Color("42"))
	case score < 33:
		style = style.Foreground(lipgloss.Color("226"))
	case score < 67:
		style = style.Foreground(lipgloss.Color("214"))
	default:
		style = style.Foreground(lipgloss.Color("196"))
	}
	if selected {
		style = style.Background(lipgloss.Color("25")).Bold(true)
	}
	return style
}

func riskTip(score int, candidateType string) string {
	switch candidateType {
	case "input":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check which /dev/input files are open; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path and confirm this process should read raw keyboard/mouse input."
		default:
			return "Tip: High risk. This process is actively reading input events - investigate immediately before deciding whether to terminate it."
		}
	case "graphical":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check the X11 socket connection; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path and confirm this process should connect to the X11 display."
		default:
			return "Tip: High risk. This process is connected to the X11 socket without an associated window - investigate immediately before deciding whether to terminate it."
		}
	case "kernel":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check which kernel module was loaded; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the kernel module name and confirm you installed it intentionally."
		default:
			return "Tip: High risk. An unrecognized kernel module is hooking keyboard events - investigate immediately before deciding whether to remove it (rmmod)."
		}
	default:
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Whitelist (l) if this process is known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path before proceeding."
		default:
			return "Tip: High risk. Investigate immediately."
		}
	}
}
