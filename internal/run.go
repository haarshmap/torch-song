package internal

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/BurntSushi/toml"
	"github.com/fhs/gompd/v2/mpd"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(110*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tickCmd(),
	)
}

func Run() {
	client, err := mpd.Dial("tcp", "localhost:6600")
	if err != nil {
		log.Fatalln(err)
	}
	defer client.Close()

	configDir := os.Getenv("TORCHSONG_CONFIG_DIR")
	if configDir == "" {
		configDir, err = os.UserConfigDir()
		if err != nil {
			log.Fatalf("config directory doesnt exist: %v", err)
		}
	}
	tsConfigDir := filepath.Join(configDir, "torchsong")
	exists, err := DirExists(tsConfigDir)
	if err != nil {
		log.Fatalf("failed to read torch song dir: %v", err)
	}
	if !exists {
		log.Fatal("no config file to be read")
	}
	configPath := filepath.Join(configDir, "torchsong", "config.toml")
	config := make(map[string]any)
	_, err = toml.DecodeFile(configPath, &config)
	if err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}
	if err := client.Add("/"); err != nil {
		log.Printf("failed to add music to queue: %v", err)
	}
	_ = client.Repeat(true)
	spin, prog, bar := InitSpinnerAndProgress()
	d := list.NewDefaultDelegate()
	d.SetSpacing(1)
	d.ShowDescription = false
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		BorderBackground(lipgloss.Color("#a54242")).
		Foreground(lipgloss.Color("#cc6666"))
	d.Styles.NormalTitle = d.Styles.NormalTitle.Foreground(lipgloss.Color("#de935f"))

	tracks, err := client.PlaylistInfo(-1, -1)
	if err != nil {
		log.Printf("failed to get playlist info: %v", err)
	}

	items := make([]list.Item, 0, len(tracks))
	for _, track := range tracks {
		filename := filepath.Base(track["file"])
		id, err := strconv.Atoi(track["Id"])
		if err != nil {
			continue
		}
		items = append(items, item{
			title: filename,
			id:    id,
		})
	}

	songList := list.New(items, d, 80, 25)

	p := tea.NewProgram(model{mpd: client, spinner: spin, progress: prog, data: config, paused: "󰏤", list: songList, bar: bar})
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}

}
