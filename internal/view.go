package internal

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	container = lipgloss.NewStyle().
		Bold(true).
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#cc6666")).
		Padding(1, 2)
)

func (m model) View() tea.View {
	var vol int
	status, _ := m.mpd.Status()
	if rawVol, ok := status["volume"]; ok {
		vol, err := strconv.Atoi(rawVol)
		if err == nil && vol >= 0 {
			vol = 100
		}
	}
	spacer := strings.Repeat("\t", 9)
	percent := (m.timePosFlag / m.durationFlag)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.spinner.View()+"torch-song",
		"current song: "+m.title,
		"",
		m.timePos+"/"+m.duration+spacer+"Volume: "+strconv.Itoa(vol),
		m.paused+"  "+m.progress.ViewAs(percent)+" "+m.repeatFlag,
		"",
	)

	v := tea.NewView(container.Render(content))
	v.AltScreen = true

	return v
}
