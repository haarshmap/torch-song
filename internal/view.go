package internal

import (
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)
var container = lipgloss.NewStyle().
	Bold(true).
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#cc6666")).
	Padding(1, 1)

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
	m.list.Title = "Torch Song"
	m.list.Styles.Title = m.list.Styles.Title.
		Foreground(lipgloss.White).
		Background(lipgloss.Color("#cc6666"))
	m.list.SetShowHelp(false)
	m.list.SetShowStatusBar(false)

	elapsed, _ := strconv.ParseFloat(status["elapsed"], 64)
	duration, _ := strconv.ParseFloat(status["duration"], 64)
	m.timePos = status["elapsed"]
	m.duration = status["duration"]
	m.timePosFlag, _ = strconv.ParseFloat(status["elapsed"], 64)
	m.durationFlag, _ = strconv.ParseFloat(status["duration"], 64)

	percent := (m.timePosFlag / m.durationFlag)

	m.timePos = FormatTime(elapsed)
	m.duration = FormatTime(duration)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		m.list.View())
	playStuff := lipgloss.JoinVertical(
		lipgloss.Left,
		"Volume: "+vol,
		m.timePos+"/"+m.duration,
		m.paused+" "+m.progress.ViewAs(percent),
		m.repeatFlag,
	)

	v := tea.NewView(
		lipgloss.JoinVertical(
			lipgloss.Left,
			container.Render(content),
			container.Render(playStuff),
		),
	)
	v.AltScreen = true
	return v
}
