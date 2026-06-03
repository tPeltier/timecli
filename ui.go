package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/manifoldco/promptui"
)

func formatElapsed(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func label(jt JobTask) string {
	return fmt.Sprintf("[%s] %s", jt.Job.Name, jt.TaskName)
}

func runPicker(cfg *Config, db *sql.DB) error {
	items := flatList(cfg)
	if len(items) == 0 {
		return fmt.Errorf("no jobs/tasks defined in config")
	}

	labels := make([]string, len(items))
	for i, jt := range items {
		labels[i] = label(jt)
	}

	prompt := promptui.Select{
		Label: "Select task",
		Items: labels,
		Size:  15,
		Keys: &promptui.SelectKeys{
			Prev:     promptui.Key{Code: promptui.KeyPrev, Display: "↑"},
			Next:     promptui.Key{Code: promptui.KeyNext, Display: "↓"},
			PageUp:   promptui.Key{Code: promptui.KeyBackward, Display: "←"},
			PageDown: promptui.Key{Code: promptui.KeyForward, Display: "→"},
		},
	}

	idx, _, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt || err == promptui.ErrEOF {
			return nil
		}
		return fmt.Errorf("prompt: %w", err)
	}

	selected := items[idx]
	active, err := activeSession(db)
	if err != nil {
		return fmt.Errorf("check active session: %w", err)
	}

	// Selected item is already running — ask to stop.
	if active != nil && active.Job == selected.Job.Name && active.Task == selected.TaskName {
		elapsed := time.Since(active.StartedAt)
		fmt.Printf("%s is already running for %s\nStop it? [y/N] ", label(selected), formatElapsed(elapsed))
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(answer)) != "y" {
			return nil
		}
		if err := stopSession(db, active); err != nil {
			return fmt.Errorf("stop session: %w", err)
		}
		fmt.Printf("Stopped %s (%s)\n", label(selected), formatElapsed(elapsed))
		return nil
	}

	// A different item is running — stop it silently before starting the new one.
	if active != nil {
		if err := stopSession(db, active); err != nil {
			return fmt.Errorf("stop previous session: %w", err)
		}
	}

	if err := startSession(db, selected.Job.Name, selected.TaskName); err != nil {
		return fmt.Errorf("start session: %w", err)
	}
	fmt.Printf("Started %s\n", label(selected))
	return nil
}

func runStatus(db *sql.DB) error {
	active, err := activeSession(db)
	if err != nil {
		return fmt.Errorf("query active session: %w", err)
	}
	if active == nil {
		fmt.Println("No active session")
		return nil
	}
	elapsed := time.Since(active.StartedAt)
	fmt.Printf("[%s] %s — running for %s\n", active.Job, active.Task, formatElapsed(elapsed))
	return nil
}
