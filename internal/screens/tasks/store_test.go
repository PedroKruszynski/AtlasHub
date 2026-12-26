package tasks

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadTasksMissingFile(t *testing.T) {
	tasks, err := loadTasks(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatalf("loadTasks() error = %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("loadTasks() returned %d tasks, want 0", len(tasks))
	}
}

func TestSaveAndLoadTasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "tasks.json")
	want := []Task{{Name: "Estudar Go"}, {Name: "Revisar projeto"}}

	if err := saveTasks(path, want); err != nil {
		t.Fatalf("saveTasks() error = %v", err)
	}

	got, err := loadTasks(path)
	if err != nil {
		t.Fatalf("loadTasks() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadTasks() = %#v, want %#v", got, want)
	}
}

func TestLoadTasksInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("write invalid JSON: %v", err)
	}

	if _, err := loadTasks(path); err == nil {
		t.Fatal("loadTasks() error = nil, want invalid JSON error")
	}
}

func TestTaskExists(t *testing.T) {
	tasks := []Task{{Name: "Estudar Go"}}

	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{name: "same name", query: "Estudar Go", want: true},
		{name: "different case", query: "estudar go", want: true},
		{name: "surrounding spaces", query: "  Estudar Go  ", want: true},
		{name: "different name", query: "Revisar projeto", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := taskExists(tasks, tt.query); got != tt.want {
				t.Errorf("taskExists(tasks, %q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestRemoveTaskAt(t *testing.T) {
	tasks := []Task{{Name: "Estudar Go"}, {Name: "Revisar projeto"}, {Name: "Ler"}}

	remaining, err := removeTaskAt(tasks, 1)
	if err != nil {
		t.Fatalf("removeTaskAt() error = %v", err)
	}
	want := []Task{{Name: "Estudar Go"}, {Name: "Ler"}}
	if !reflect.DeepEqual(remaining, want) {
		t.Fatalf("removeTaskAt() = %#v, want %#v", remaining, want)
	}
	if len(tasks) != 3 {
		t.Fatalf("removeTaskAt() modified input, got %d tasks", len(tasks))
	}
}

func TestRemoveTaskAtInvalidIndex(t *testing.T) {
	tasks := []Task{{Name: "Estudar Go"}}

	for _, index := range []int{-1, len(tasks)} {
		if _, err := removeTaskAt(tasks, index); err == nil {
			t.Errorf("removeTaskAt(tasks, %d) error = nil, want error", index)
		}
	}
}
