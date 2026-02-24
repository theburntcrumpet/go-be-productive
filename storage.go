package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type SessionData struct {
	Tasks   []Task    `json:"tasks"`
	SavedAt time.Time `json:"saved_at"`
}

func storagePath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	dir := filepath.Join(configDir, "go-be-productive")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "session.json")
}

func loadSession() (*SessionData, error) {
	path := storagePath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func saveSession(tasks []Task) error {
	session := SessionData{
		Tasks:   tasks,
		SavedAt: time.Now(),
	}
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storagePath(), data, 0644)
}

func clearSession() error {
	return os.Remove(storagePath())
}

func incompleteCount(tasks []Task) int {
	n := 0
	for _, t := range tasks {
		if !t.Done {
			n++
		}
	}
	return n
}
