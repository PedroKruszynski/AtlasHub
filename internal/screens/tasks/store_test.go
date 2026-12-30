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
	want := []Task{
		{Name: "Estudar Go", TotalSeconds: 36_000, Tag: "work"},
		{Name: "Revisar projeto", TotalSeconds: 0},
	}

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
	store, err := loadTaskStore(path)
	if err != nil {
		t.Fatalf("loadTaskStore() error = %v", err)
	}
	if !reflect.DeepEqual(store.Attributes.Custom.Tags, []string{}) {
		t.Errorf("custom tags = %#v, want empty array", store.Attributes.Custom.Tags)
	}
	if !reflect.DeepEqual(store.Tasks, want) {
		t.Errorf("stored tasks = %#v, want %#v", store.Tasks, want)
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

func TestTaskExistsExcept(t *testing.T) {
	tasks := []Task{{Name: "Estudar Go"}, {Name: "Revisar projeto"}}
	tests := []struct {
		name  string
		query string
		index int
		want  bool
	}{
		{name: "same task name", query: "Estudar Go", index: 0, want: false},
		{name: "same task with different case", query: "estudar go", index: 0, want: false},
		{name: "other task name", query: "Revisar projeto", index: 0, want: true},
		{name: "new task name", query: "Ler", index: 0, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := taskExistsExcept(tasks, test.query, test.index); got != test.want {
				t.Errorf("taskExistsExcept(tasks, %q, %d) = %v, want %v", test.query, test.index, got, test.want)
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

func TestAddTaskTime(t *testing.T) {
	tasks := []Task{{Name: "Estudar Go", TotalSeconds: 30}}

	updated, err := addTaskTime(tasks, "estudar go", 60)
	if err != nil {
		t.Fatalf("addTaskTime() error = %v", err)
	}
	if got, want := updated[0].TotalSeconds, int64(90); got != want {
		t.Fatalf("total seconds = %d, want %d", got, want)
	}
	if got, want := tasks[0].TotalSeconds, int64(30); got != want {
		t.Fatalf("addTaskTime() modified input total to %d, want %d", got, want)
	}
}

func TestAddTaskTimeSupportsTenThousandHours(t *testing.T) {
	tasks := []Task{{Name: "Long task"}}
	const tenThousandHoursSeconds int64 = 10_000 * 60 * 60

	updated, err := addTaskTime(tasks, "Long task", tenThousandHoursSeconds)
	if err != nil {
		t.Fatalf("addTaskTime() error = %v", err)
	}
	if got, want := updated[0].TotalSeconds, tenThousandHoursSeconds; got != want {
		t.Fatalf("total seconds = %d, want %d", got, want)
	}
}

func TestAddTaskTimeRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		tasks  []Task
		task   string
		amount int64
	}{
		{name: "negative time", tasks: []Task{{Name: "Task"}}, task: "Task", amount: -1},
		{name: "overflow", tasks: []Task{{Name: "Task", TotalSeconds: int64(^uint64(0) >> 1)}}, task: "Task", amount: 1},
		{name: "missing task", tasks: []Task{{Name: "Task"}}, task: "Other", amount: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := addTaskTime(tt.tasks, tt.task, tt.amount); err == nil {
				t.Fatal("addTaskTime() error = nil, want error")
			}
		})
	}
}

func TestLoadTasksWithOptionalFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	data := `{"attributes":{"custom":{"tags":[]}},"tasks":[{"name":"Task without optional values"}]}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write task store: %v", err)
	}

	tasks, err := loadTasks(path)
	if err != nil {
		t.Fatalf("loadTasks() error = %v", err)
	}
	if len(tasks) != 1 || tasks[0].TotalSeconds != 0 || tasks[0].Tag != "" {
		t.Fatalf("loaded tasks = %#v, want one task with zero total seconds", tasks)
	}
}

func TestLoadTasksRejectsOldArrayFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte(`[{"name":"Old task"}]`), 0o600); err != nil {
		t.Fatalf("write old task format: %v", err)
	}

	if _, err := loadTasks(path); err == nil {
		t.Fatal("loadTasks() error = nil, want unsupported old format error")
	}
}

func TestSaveTasksPreservesCustomTags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := newTaskStore()
	store.Attributes.Custom.Tags = []string{"work", "personal"}
	if err := saveTaskStore(path, store); err != nil {
		t.Fatalf("save task store with custom tags: %v", err)
	}

	tasks := []Task{{Name: "New task", Tag: "work"}}
	if err := saveTasks(path, tasks); err != nil {
		t.Fatalf("save tasks: %v", err)
	}

	got, err := loadTaskStore(path)
	if err != nil {
		t.Fatalf("load saved store: %v", err)
	}
	if !reflect.DeepEqual(got.Attributes.Custom.Tags, []string{"work", "personal"}) {
		t.Errorf("custom tags after save = %#v, want [work personal]", got.Attributes.Custom.Tags)
	}
	if !reflect.DeepEqual(got.Tasks, tasks) {
		t.Errorf("saved tasks = %#v, want %#v", got.Tasks, tasks)
	}
}

func TestAddCustomTag(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		tag  string
		want []string
	}{
		{name: "adds new tag", tags: []string{"work"}, tag: "personal", want: []string{"work", "personal"}},
		{name: "ignores duplicate case-insensitively", tags: []string{"Work"}, tag: "work", want: []string{"Work"}},
		{name: "trims new tag", tags: []string{}, tag: "  personal  ", want: []string{"personal"}},
		{name: "ignores empty tag", tags: []string{"work"}, tag: "  ", want: []string{"work"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := addCustomTag(test.tags, test.tag)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("addCustomTag() = %#v, want %#v", got, test.want)
			}
		})
	}
}
