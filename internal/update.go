package internal

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keybinds := m.data["Keybinds"].(map[string]any)
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case keybinds["play"]:
			m.pausedFlag = !m.pausedFlag
			if m.pausedFlag {
				m.mpd.Pause(false)
			} else {
				m.mpd.Pause(true)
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
			total := 0
			total += 5
			if total > 100 {
				total = 100
			}
			m.mpd.SetVolume(total)
			return m, nil
		case keybinds["vol-down"]:
			total := 0
			total -= 5
			if total < 0 {
				total = 0
			}
			m.mpd.SetVolume(total)
			return m, nil
		case keybinds["repeat"]:
			m.repeat = !m.repeat
			if m.repeat {
				m.mpd.Repeat(true)
			} else {
				m.mpd.Repeat(false)
			}
			return m, nil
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
