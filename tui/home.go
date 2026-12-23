package tui

import (
	"fmt"
	"image/color"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/veryshyjelly/eitri/core"
	"github.com/veryshyjelly/eitri/internal/display"
)

// View renders the current state of the application into a Bubble Tea View.
// It conditionally delegates rendering to the help screen, the idle waiting screen,
// or the main problem interface based on the current mode and URL state.
func (m Model) View() tea.View {
	if m.width < 20 || m.height < 8 {
		view := tea.NewView(lipgloss.NewStyle().MaxWidth(max(1, m.width)).MaxHeight(max(1, m.height)).Render("Terminal too small"))
		view.AltScreen = true
		view.MouseMode = tea.MouseModeCellMotion
		return view
	}

	// compose all the layers
	compositer := lipgloss.NewCompositor(m.renderHeader(), m.renderMiddle(), m.renderBody())
	// render the view inside a bordered box
	s := containerStyle.
		Height(m.height + 2).
		Width(m.width + 2).
		Render(compositer.Render())

	v := tea.NewView(s)
	v.MouseMode = tea.MouseModeCellMotion
	v.AltScreen = true
	return v
}

// renderHeader shows the problem title and any config reload notice on separate lines.
func (m Model) renderHeader() *lipgloss.Layer {
	title := m.Title
	if len(m.history) > 1 {
		title = fmt.Sprintf("[%d/%d] %s", m.active+1, len(m.history), title)
	}
	if m.errorText != "" {
		title = m.errorText
	}
	if m.notice != "" {
		title = m.notice
	}
	title = strings.SplitN(title, "\n", 2)[0]
	if len(title) > 1024 {
		title = strings.ToValidUTF8(title[:1024], "�")
	}
	content := headerStyle.Width(max(1, m.width)).MaxHeight(1).Render(display.Plain(title))
	changedLayer := lipgloss.NewLayer("˙").X(m.width - 2)
	hint := "r run   a add   s save   ? help"
	if len(m.history) > 1 {
		hint += "   [ ] problem"
	}
	switch {
	case m.Interactive:
		hint = "Interactive · no local judge"
	case len(m.Tests) == 0:
		hint = "No samples · a add"
	case m.Status != core.Accepted && m.Status != core.NotAvailable && m.Status != core.Running:
		hint = "d next failure   " + hint
	}
	if m.watching && m.Config.RunOnSave && !m.Interactive && len(m.Tests) > 0 {
		hint = "watching   " + hint
	}
	layer := lipgloss.NewLayer(content)
	if m.reloadNotice != "" {
		notice := labelStyle.Width(m.width).MaxWidth(m.width).MaxHeight(1).
			AlignHorizontal(lipgloss.Center).Render(display.Plain(m.reloadNotice))
		layer.AddLayers(lipgloss.NewLayer(notice).Y(1))
	} else if lipgloss.Width(hint) <= m.width {
		layer.AddLayers(lipgloss.NewLayer(labelStyle.Render(hint)).Y(1).X((m.width - lipgloss.Width(hint)) / 2))
	}
	if m.fileChanged {
		layer.AddLayers(changedLayer)
	}
	return layer
}

// renderMiddle renders the middle status bar layer, displaying the current execution
// status (AC, WA, TLE, etc.), performance metrics (time/memory), and interactive
// test case navigation dots.
func (m Model) renderMiddle() *lipgloss.Layer {
	style := lipgloss.NewStyle()
	status := string(m.Status)
	switch m.Status {
	case core.NotAvailable:
		status = style.Faint(true).Render(status)
	case core.Running:
		status = style.Faint(true).Foreground(Theme.Warning).Render(status)
	case core.Accepted:
		status = style.Foreground(Theme.Success).Render(status)
	default:
		status = style.Foreground(Theme.Error).Render(status)
	}
	content := "Status: " + status
	if len(m.Tests) > 0 {
		test := m.Tests[m.index]
		selected := fmt.Sprintf("  #%d/%d %s", m.index+1, len(m.Tests), test.Status)
		if lipgloss.Width(content+selected) < m.width {
			content += selected
		}
		if test.Status != core.NotAvailable && test.Status != core.CompilationError {
			metrics := fmt.Sprintf(" %.3fs", test.Time)
			if runtime.GOOS != "windows" {
				metrics += fmt.Sprintf(" %.2fMiB", float64(test.Memory)/1024)
			}
			if lipgloss.Width(content+metrics) < m.width {
				content += metrics
			}
		}
	}
	statusLayer := lipgloss.NewLayer(content).X(1)
	// Bound work and width by the terminal, not the total number of cases.
	count := min(len(m.Tests), max(0, (m.width-lipgloss.Width(content)-2)/2))
	start := min(max(0, m.index-count/2), len(m.Tests)-count)
	var dots strings.Builder
	for i := start; i < start+count; i++ {
		var dot string
		if i == m.index {
			dot = "● "
		} else {
			dot = "○ "
		}
		var clr color.Color
		switch m.Tests[i].Status {
		case core.Accepted:
			clr = lipgloss.Green
		case core.NotAvailable:
			clr = lipgloss.White
		default:
			clr = lipgloss.Red
		}
		dots.WriteString(lipgloss.NewStyle().Foreground(clr).Render(dot))
	}
	dotsLayers := lipgloss.NewLayer(dots.String()).X(m.width - lipgloss.Width(dots.String()))

	return lipgloss.NewLayer("", dotsLayers, statusLayer).Y(2)
}

// renderBody renders the main body layer containing the side-by-side split viewports.
// It dynamically labels the panes based on the current viewing mode (e.g., "Input" vs "Output").
func (m Model) renderBody() *lipgloss.Layer {
	var h, w int
	var leftX, leftY int
	var rightX, rightY int

	if m.orientation == Vertical {
		h = max(2, (m.height-5)/2)
		w = max(1, m.width)
		leftX = 0
		leftY = 0
		rightX = 0
		rightY = (m.height-5)/2 + 1
	} else {
		h = max(2, m.height-5)
		w = max(1, m.width/2)
		leftX = 0
		leftY = 0
		rightX = (m.width + 1) / 2
		rightY = 0
	}

	style := textAreaStyle.Height(h).Width(w)

	// select the appropriate labels
	labels := [][]string{
		{"Input", "Answer"},
		{"Input", "Output"},
		{"Input", "Error"},
		{"Answer", "Output"},
	}[m.mode]

	// Create input layer
	leftLayer := lipgloss.NewLayer(
		style.Render(
			fmt.Sprintf("%s\n%s",
				lipgloss.PlaceHorizontal(max(1, w-1), lipgloss.Center, labelStyle.Render(labels[0])),
				m.leftViewPort.View(),
			),
		),
	).X(leftX).Y(leftY)

	// Create output layer
	rightLayer := lipgloss.NewLayer(
		style.Render(
			fmt.Sprintf("%s\n%s",
				lipgloss.PlaceHorizontal(max(1, w-1), lipgloss.Center, labelStyle.Render(labels[1])),
				m.rightViewPort.View(),
			),
		),
	).X(rightX).Y(rightY)

	return lipgloss.NewLayer("", leftLayer, rightLayer).Y(3)
}

// wrapContent formats a multi-line string for display in the UI viewports.
// It applies alternating background/foreground styles to adjacent lines to create
// a "zebra-stripe" effect for improved readability, and wraps the text to the specified width.
func wrapContent(content string, width int) string {
	const maxDisplayBytes = 64 << 10
	const maxDisplayLines = 2000
	truncated := len(content) > maxDisplayBytes
	if truncated {
		content = strings.ToValidUTF8(content[:maxDisplayBytes], "�")
	}

	oddStyle := lipgloss.NewStyle()
	evenStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#E6F0FF"))

	lines := strings.SplitN(display.Plain(content), "\n", maxDisplayLines+1)
	if len(lines) > maxDisplayLines {
		lines = lines[:maxDisplayLines]
		truncated = true
	}
	if truncated {
		lines = append(lines, "… display truncated (64 KiB / 2000 lines)")
	}
	for i, line := range lines {
		if i%2 == 0 {
			lines[i] = oddStyle.Render(line)
		} else {
			lines[i] = evenStyle.Render(line)
		}
	}

	return lipgloss.NewStyle().
		Width(width).
		Render(strings.Join(lines, "\n"))
}
