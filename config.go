package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Task = string

type Job struct {
	Name     string   `yaml:"name"`
	Billable bool     `yaml:"billable"`
	Tasks    []Task   `yaml:"tasks"`
}

type Config struct {
	Jobs []Job `yaml:"jobs"`
}

type Paths struct {
	ConfigFile string
	DBFile     string
}

func resolvePaths() Paths {
	if dir := os.Getenv("TIMECLI_DIR"); dir != "" {
		return Paths{
			ConfigFile: filepath.Join(dir, "config.yaml"),
			DBFile:     filepath.Join(dir, "time.db"),
		}
	}

	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		home, _ := os.UserHomeDir()
		configHome = filepath.Join(home, ".config")
	}

	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, _ := os.UserHomeDir()
		dataHome = filepath.Join(home, ".local", "share")
	}

	return Paths{
		ConfigFile: filepath.Join(configHome, "timecli", "config.yaml"),
		DBFile:     filepath.Join(dataHome, "timecli", "time.db"),
	}
}

var exampleConfig = `# timecli configuration
# Add your jobs and tasks here.

jobs:
  - name: ClientA
    billable: true
    tasks:
      - Development
      - Meetings

  - name: ClientB
    billable: true
    tasks:
      - Development

  - name: Personal
    billable: false
    tasks:
      - Admin
      - Learning
`

func loadConfig(path string) (*Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, fmt.Errorf("create config dir: %w", err)
		}
		if err := os.WriteFile(path, []byte(exampleConfig), 0644); err != nil {
			return nil, fmt.Errorf("write example config: %w", err)
		}
		fmt.Printf("Created example config at %s\nPlease edit it, then run timecli again.\n", path)
		os.Exit(0)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// JobTask is a flat job+task combo used in the picker.
type JobTask struct {
	Job      Job
	TaskName string
}

func flatList(cfg *Config) []JobTask {
	var items []JobTask
	for _, job := range cfg.Jobs {
		for _, task := range job.Tasks {
			items = append(items, JobTask{Job: job, TaskName: task})
		}
	}
	return items
}
