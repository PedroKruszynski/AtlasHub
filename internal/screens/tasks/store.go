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
	Tag          string `json:"tag"`
}

type TaskStore struct {
	Attributes TaskStoreAttributes `json:"attributes"`
	Tasks      []Task              `json:"tasks"`
}

type TaskStoreAttributes struct {
	Custom TaskCustomAttributes `json:"custom"`
}

type TaskCustomAttributes struct {
	Tags []string `json:"tags"`
}

func newTaskStore() TaskStore {
	return TaskStore{
		Attributes: TaskStoreAttributes{
			Custom: TaskCustomAttributes{Tags: []string{}},
		},
		Tasks: []Task{},
	}
}

func taskExists(tasks []Task, name string) bool {
	for _, task := range tasks {
		if strings.EqualFold(strings.TrimSpace(task.Name), strings.TrimSpace(name)) {
			return true
		}
	}

	return false
}

func taskExistsExcept(tasks []Task, name string, excludedIndex int) bool {
	for index, task := range tasks {
		if index == excludedIndex {
			continue
		}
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
	store, err := loadTaskStore(path)
	if err != nil {
		return nil, err
	}
	return store.Tasks, nil
}

func loadTaskStore(path string) (TaskStore, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return newTaskStore(), nil
	}
	if err != nil {
		return TaskStore{}, fmt.Errorf("read tasks: %w", err)
	}

	var store TaskStore
	if err := json.Unmarshal(data, &store); err != nil {
		return TaskStore{}, fmt.Errorf("decode tasks: %w", err)
	}
	if store.Attributes.Custom.Tags == nil {
		store.Attributes.Custom.Tags = []string{}
	}
	if store.Tasks == nil {
		store.Tasks = []Task{}
	}
	return store, nil
}

func addCustomTag(tags []string, tag string) []string {
	tag = strings.TrimSpace(tag)
	updated := append([]string(nil), tags...)
	if tag == "" {
		return updated
	}
	for _, existing := range updated {
		if strings.EqualFold(strings.TrimSpace(existing), tag) {
			return updated
		}
	}
	return append(updated, tag)
}

func saveTasks(path string, tasks []Task) error {
	store, err := loadTaskStore(path)
	if err != nil {
		return err
	}
	store.Tasks = tasks
	return saveTaskStore(path, store)
}

func saveTaskStore(path string, store TaskStore) error {
	data, err := marshalTaskStore(store)
	if err != nil {
		return err
	}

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

func marshalTaskStore(store TaskStore) ([]byte, error) {
	if store.Attributes.Custom.Tags == nil {
		store.Attributes.Custom.Tags = []string{}
	}
	if store.Tasks == nil {
		store.Tasks = []Task{}
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode tasks: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

func tasksFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}

	return filepath.Join(configDir, "AtlasHub", "tasks.json"), nil
}
