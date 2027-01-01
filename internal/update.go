package internal

import (
	"log"
	"os/exec"
	"strconv"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keybinds := m.data["Keybinds"].(map[string]any)
	status, _ := m.mpd.Status()
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		_, _ = docStyle.GetFrameSize()

		listHeight := m.list.Paginator.PerPage + 16

		maxHeight := msg.Height - 4
		if listHeight > maxHeight {
			listHeight = maxHeight
		}

		m.list.SetSize(msg.Width, listHeight)

		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	case tickMsg:
		m.updateChartData()
		return m, tickCmd()

	case tea.KeyPressMsg:
		switch msg.String() {
		case "a":
			check := m.list.SelectedItem().(item)
			m.pausedFlag = true
			m.paused = ""
			if err := m.mpd.PlayID(check.id); err != nil {
				log.Printf("PlayID error: %v", err)
				return m, nil
			}

			if err := m.mpd.Play(-1); err != nil {
				log.Printf("Play error: %v", err)
				return m, nil
			}
			m.mpd.Play(check.id)
			return m, nil
		case "s":
			m.list.SetFilterState(list.Filtering)
			return m, nil
		case keybinds["play"]:
			m.pausedFlag = !m.pausedFlag
			if !m.pausedFlag {
				m.mpd.Pause(true)
				m.paused = "󰏤"
			} else {
				m.mpd.Pause(false)
				m.paused = ""
			}
			return m, nil
		case keybinds["next"]:
			m.list.CursorUp()
			m.paused = ""
			return m, nil
		case keybinds["prev"]:
			m.list.CursorDown()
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
			status, err := m.mpd.Status()
			if err == nil {
				isRepeat := status["repeat"] == "1"
				_ = m.mpd.Repeat(!isRepeat)
				if !isRepeat {
					_ = exec.Command("mpc", "single", "on").Run()
					m.repeatFlag = "repeat"
				} else {
					_ = exec.Command("mpc", "single", "off").Run()
					m.repeatFlag = ""
				}
			}
			return m, nil
		case "ctrl+c", "q":
			m.mpd.Clear()
			return m, tea.Quit
		}
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}
