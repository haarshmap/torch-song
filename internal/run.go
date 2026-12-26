package internal

import (
	"log"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/BurntSushi/toml"
	"github.com/fhs/gompd/mpd"
)

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func Run() {
	// Connect to MPD server
	client, err := mpd.Dial("tcp", "localhost:6600")
	if err != nil {
		log.Fatalln(err)
	}
	defer client.Close()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("failed to access user home dir: %v", err)
	}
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
	Dir := config["Directory"].(map[string]any)
	music := Dir["path"].(string)
	filePath := filepath.Join(homeDir, music)
	err = client.Add(filePath)

	spin, prog := InitSpinnerAndProgress()
	p := tea.NewProgram(model{mpd: client, spinner: spin, progress: prog, data: config})
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}

}
