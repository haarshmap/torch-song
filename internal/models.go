package internal

import (
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"github.com/ioksc/gompv"
)

type model struct {
	mpv          *gompv.Client
	title        string
	timePos      string
	timePosFlag  float64
	paused       string
	repeat       bool
	repeatFlag   string
	playlistPos  int
	duration     string
	durationFlag float64
	spinner      spinner.Model
	progress     progress.Model
	data         map[string]any
}
