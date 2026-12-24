package internal

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ioksc/gompv"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keybinds := m.data["Keybinds"].(map[string]any)
	switch msg := msg.(type) {
	case gompv.Event:
		if name, value, ok := msg.PropertyString(); ok && name == "media-title" {
			m.title = value
		}
		if name, value, ok := msg.PropertyFloat(); ok && name == "time-pos" {
			m.timePos = FormatTime(value)
			m.timePosFlag = value
		}
		if name, value, ok := msg.PropertyFloat(); ok && name == "duration" {
			m.duration = FormatTime(value)
			m.durationFlag = value
		}
		if name, value, ok := msg.PropertyFloat(); ok && name == "playlist-pos" {
			index := value
			m.playlistPos = int(index)
		}
		if name, value, ok := msg.PropertyBool(); ok && name == "pause" {
			if value {
				m.paused = "󰏤"
			}
			if !value {
				m.paused = ""
			}
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case keybinds["play"]:
			m.mpv.TogglePause()
			return m, nil
		case keybinds["next"]:
			m.mpv.Next()
			return m, nil
		case keybinds["prev"]:
			m.mpv.Prev()
			return m, nil
		case keybinds["mute"]:
			m.mpv.ToggleMute()
			return m, nil
		case keybinds["shuffle"]:
			m.mpv.Shuffle()
			return m, nil
		case keybinds["vol-up"]:
			total, _ := m.mpv.GetVolume()
			total += 5
			if total > 100 {
				total = 100
			}
			m.mpv.SetVolume(total)
			return m, nil
		case keybinds["vol-down"]:
			total, _ := m.mpv.GetVolume()
			total -= 5
			if total < 0 {
				total = 0
			}
			m.mpv.SetVolume(total)
			return m, nil
		case keybinds["repeat"]:
			m.repeat = !m.repeat
			if m.repeat {
				m.repeatFlag = "repeat"
				m.mpv.Send("set_property", "loop-file", "inf")
			} else {
				m.repeatFlag = ""
				m.mpv.Send("set_property", "loop-file", "no")
			}
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	}
	return m, nil
}
