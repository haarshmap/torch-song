package internal

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keybinds := m.data["Keybinds"].(map[string]any)
	status, _ := m.mpd.Status()
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case keybinds["play"]:
			m.pausedFlag = !m.pausedFlag
			if m.pausedFlag {
				m.mpd.Pause(true)
			} else {
				m.mpd.Play(-1)
			}
			return m, nil
		case keybinds["next"]:
			m.mpd.Next()
			return m, nil
		case keybinds["prev"]:
			m.mpd.Previous()
			return m, nil
		case keybinds["shuffle"]:
			m.mpd.Shuffle(-1, -1)
			return m, nil
		case keybinds["vol-up"]:
			var rawVol int
			if Vol, ok := status["volume"]; ok {
				vol, err := strconv.Atoi(Vol)
				if err == nil && vol >= 0 {
					rawVol = vol
				}
			}
			rawVol += 5
			if rawVol > 100 {
				rawVol = 100
			}
			m.mpd.SetVolume(rawVol)
			return m, nil
		case keybinds["vol-down"]:
			var rawVol int
			if Vol, ok := status["volume"]; ok {
				vol, err := strconv.Atoi(Vol)
				if err == nil {
					rawVol = vol
				}
			}
			rawVol -= 5
			if rawVol < 0 {
				rawVol = 0
			}
			m.mpd.SetVolume(rawVol)
			return m, nil
		case keybinds["repeat"]:
			m.repeat = !m.repeat
			if m.repeat {
				m.mpd.Repeat(true)
				m.repeatFlag = "repeat"
			} else {
				m.mpd.Repeat(false)
				m.repeatFlag = ""
			}
			return m, nil
		case "ctrl+c", "q":
			m.mpd.Pause(true)
			return m, tea.Quit
		}
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	}
	return m, nil
}
