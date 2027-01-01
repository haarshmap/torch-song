package internal

import (
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/mosaic"
)

var docStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#de935f"))
var curStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#cc6666"))
var container = lipgloss.NewStyle().
	Bold(true).
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#cc6666")).
	Width(121).
	Padding(1, 2)
var containerBottom = lipgloss.NewStyle().
	Bold(true).
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#cc6666")).
	Width(158).
	Padding(1, 1)
var containerRight = lipgloss.NewStyle().
	Bold(true).
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#cc6666")).
	Padding(1, 1)
var containerArt = lipgloss.NewStyle().
	Bold(true).
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("#cc6666")).
	Height(18).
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

	relPath := song["file"]
	var artContent string
	if song["file"] != "" {
		path := strings.TrimSuffix(relPath, filepath.Ext(relPath))
		home, _ := os.UserHomeDir()
		artPath := filepath.Join(home, "Music", path+".png")
		file, _ := os.Open(artPath)
		defer file.Close()
		img, _, _ := image.Decode(file)
		artRenderer := mosaic.New().
			Width(66).
			Height(26)
		artContent = artRenderer.Render(img)

	}
	// placements and stuff
	contentList := m.list.View()
	bars := m.bar.View()

	rightContent := lipgloss.JoinVertical(
		lipgloss.Left,
		containerRight.Render(bars),
		containerArt.Render(artContent),
	)

	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		container.Render(contentList),
		rightContent,
	)

	playStuff := lipgloss.JoinVertical(
		lipgloss.Left,
		docStyle.Render("Volume: ")+curStyle.Render(vol),
		docStyle.Render("Now playing: ")+curStyle.Render(m.title),
		"",
		docStyle.Render(m.timePos+"/"+m.duration),
		curStyle.Render(m.paused)+" "+m.progress.ViewAs(percent),
		docStyle.Render(m.repeatFlag),
	)

	v := tea.NewView(
		lipgloss.JoinVertical(
			lipgloss.Left,
			content,
			containerBottom.Render(playStuff),
		),
	)
	v.AltScreen = true
	return v
}
