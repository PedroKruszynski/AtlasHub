package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Task struct {
	Name         string `json:"name"`
	TotalSeconds int64  `json:"total_seconds"`
}

func taskExists(tasks []Task, name string) bool {
	for _, task := range tasks {
		if strings.EqualFold(strings.TrimSpace(task.Name), strings.TrimSpace(name)) {
			return true
		}
	}

	return false
}

func removeTaskAt(tasks []Task, index int) ([]Task, error) {
	if index < 0 || index >= len(tasks) {
		return nil, fmt.Errorf("task index %d out of range", index)
	}

	remaining := make([]Task, 0, len(tasks)-1)
	remaining = append(remaining, tasks[:index]...)
	remaining = append(remaining, tasks[index+1:]...)
	return remaining, nil
}

func addTaskTime(tasks []Task, name string, seconds int64) ([]Task, error) {
	if seconds < 0 {
		return nil, fmt.Errorf("task time cannot be negative")
	}

	updated := append([]Task(nil), tasks...)
	for index := range updated {
		if !strings.EqualFold(strings.TrimSpace(updated[index].Name), strings.TrimSpace(name)) {
			continue
		}
		if seconds > math.MaxInt64-updated[index].TotalSeconds {
			return nil, fmt.Errorf("task time exceeds supported range")
		}
		updated[index].TotalSeconds += seconds
		return updated, nil
	}

	return nil, fmt.Errorf("task %q not found", name)
}

func loadTasks(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("decode tasks: %w", err)
	}
	if tasks == nil {
		tasks = []Task{}
	}

	return tasks, nil
}

func saveTasks(path string, tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tasks: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create task directory: %w", err)
	}

	file, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary task file: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("set task file permissions: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write tasks: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync tasks: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close tasks: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace tasks file: %w", err)
	}

	return nil
}

func tasksFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}

	return filepath.Join(configDir, "AtlasHub", "tasks.json"), nil
}
