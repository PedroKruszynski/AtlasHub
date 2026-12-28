package tasks

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPushTasksFile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	runTestGit(t, "", "init", "--bare", remote)

	seed := filepath.Join(root, "seed")
	runTestGit(t, "", "init", seed)
	runTestGit(t, seed, "config", "user.name", "Test")
	runTestGit(t, seed, "config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(seed, "README.md"), []byte("task backup\n"), 0o600); err != nil {
		t.Fatalf("write seed README: %v", err)
	}
	runTestGit(t, seed, "add", "README.md")
	runTestGit(t, seed, "commit", "-m", "Initialize repository")
	runTestGit(t, seed, "push", remote, "HEAD:refs/heads/main")
	runTestGit(t, "", "--git-dir", remote, "symbolic-ref", "HEAD", "refs/heads/main")

	tasksPath := filepath.Join(root, "AtlasHub", "tasks.json")
	tasks := []Task{{Name: "Initial", TotalSeconds: 3600}}
	if err := saveTasks(tasksPath, tasks); err != nil {
		t.Fatalf("save initial tasks: %v", err)
	}
	if err := pushTasksFile(context.Background(), tasksPath, remote); err != nil {
		t.Fatalf("pushTasksFile() error = %v", err)
	}

	tasks = []Task{{Name: "Updated", TotalSeconds: 7200}}
	if err := saveTasks(tasksPath, tasks); err != nil {
		t.Fatalf("save updated tasks: %v", err)
	}
	if err := pushTasksFile(context.Background(), tasksPath, remote); err != nil {
		t.Fatalf("pushTasksFile() second push error = %v", err)
	}

	gotTasks, err := exec.Command("git", "--git-dir", remote, "show", "main:tasks.json").Output()
	if err != nil {
		t.Fatalf("read tasks from remote: %v", err)
	}
	wantTasks, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read local tasks: %v", err)
	}
	if string(gotTasks) != string(wantTasks) {
		t.Errorf("remote tasks = %s, want %s", gotTasks, wantTasks)
	}

	gotReadme, err := exec.Command("git", "--git-dir", remote, "show", "main:README.md").Output()
	if err != nil {
		t.Fatalf("read README from remote: %v", err)
	}
	if string(gotReadme) != "task backup\n" {
		t.Errorf("remote README = %q, want unchanged README", gotReadme)
	}
}

func TestPushTasksFileToEmptyRemote(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	root := t.TempDir()
	remote := filepath.Join(root, "empty.git")
	runTestGit(t, "", "init", "--bare", remote)

	tasksPath := filepath.Join(root, "AtlasHub", "tasks.json")
	if err := saveTasks(tasksPath, []Task{{Name: "First task"}}); err != nil {
		t.Fatalf("save tasks: %v", err)
	}
	if err := pushTasksFile(context.Background(), tasksPath, remote); err != nil {
		t.Fatalf("pushTasksFile() error = %v", err)
	}

	got, err := exec.Command("git", "--git-dir", remote, "show", "HEAD:tasks.json").Output()
	if err != nil {
		t.Fatalf("read tasks from empty remote: %v", err)
	}
	want, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read local tasks: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("remote tasks = %s, want %s", got, want)
	}
}

func runTestGit(t *testing.T, directory string, args ...string) []byte {
	t.Helper()
	if directory != "" {
		args = append([]string{"-C", directory}, args...)
	}
	output, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
	return output
}
