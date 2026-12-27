package internal

import (
	"path/filepath"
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
	var vol string
	song, _ := m.mpd.CurrentSong()
	status, _ := m.mpd.Status()
	if rawVol, ok := status["volume"]; ok {
		vol = rawVol
	}
	m.title = song["Title"]
	if m.title == "" {
		filename := filepath.Base(song["file"])
		m.title = strings.TrimSuffix(filename, filepath.Ext(filename))
	}
	spacer := strings.Repeat("\t", 9)
	percent := (m.timePosFlag / m.durationFlag)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.spinner.View()+"torch-song",
		"current song: "+m.title,
		"",
		m.timePos+"/"+m.duration+spacer+"Volume: "+vol,
		m.paused+"  "+m.progress.ViewAs(percent)+" "+m.repeatFlag,
		"",
	)
	v := tea.NewView(container.Render(content))
	v.AltScreen = true

	return v
}
