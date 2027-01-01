package internal

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/fhs/gompd/v2/mpd"
)

type model struct {
	mpd          *mpd.Client
	title        string
	timePos      string
	timePosFlag  float64
	pausedFlag   bool
	paused       string
	repeat       bool
	repeatFlag   string
	playlistPos  int
	duration     string
	durationFlag float64
	spinner      spinner.Model
	progress     progress.Model
	list         list.Model
	data         map[string]any
	items        []list.Item
	choice       string
	styles       styles
	quitting     bool
	selected     bool
	bar          barchart.Model
}

type item struct {
	title, desc string
	id          int
}
type itemDelegate struct {
	styles *styles
}

type styles struct {
	title        lipgloss.Style
	item         lipgloss.Style
	selectedItem lipgloss.Style
	pagination   lipgloss.Style
	help         lipgloss.Style
	quitText     lipgloss.Style
}
