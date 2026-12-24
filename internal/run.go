package internal

import (
	"context"
	"log"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/BurntSushi/toml"
	"github.com/ioksc/gompv"
)

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func Run() {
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
	socketPath := "/tmp/mpv.sock"
	server, client, err := gompv.StartAndConnect(context.Background(), socketPath, filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Stop()
	defer client.Close()

	err = client.ObserveProperties("media-title", "time-pos", "pause", "duration", "playlist-pos")
	if err != nil {
		log.Printf("Failed to observe properties")
	}
	spin, prog := InitSpinnerAndProgress()
	p := tea.NewProgram(model{mpv: client, spinner: spin, progress: prog, data: config})
	go func() {
		for ev := range client.Events() {
			p.Send(ev)
		}
	}()

	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}

}
