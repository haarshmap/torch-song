package internal

import (
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 4)

func (m model) View() tea.View {
	//var vol string
	song, _ := m.mpd.CurrentSong()
	status, _ := m.mpd.Status()
	//if rawVol, ok := status["volume"]; ok {
	//vol = rawVol
	//}
	m.title = song["Title"]
	if m.title == "" {
		filename := filepath.Base(song["file"])
		m.title = strings.TrimSuffix(filename, filepath.Ext(filename))
	}

	elapsed, _ := strconv.ParseFloat(status["elapsed"], 64)
	duration, _ := strconv.ParseFloat(status["duration"], 64)
	m.timePos = status["elapsed"]
	m.duration = status["duration"]

	m.timePos = FormatTime(elapsed)
	m.duration = FormatTime(duration)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.spinner.View()+" Torch Song",
		m.list.View(),
		m.timePos+"/"+m.duration,
		m.progress.View(),
	)
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
