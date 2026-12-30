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

func TestPullTasksFileBacksUpLocalAndUsesRemoteBytes(t *testing.T) {
	remoteData := []byte("{\n  \"attributes\": {\"custom\": {\"tags\": [\"remote\"]}},\n  \"tasks\": [{\"name\": \"Remote task\", \"total_seconds\": 42, \"tag\": \"remote\"}]\n}\n")
	remote := createTestRemote(t, remoteData)

	tasksPath := filepath.Join(t.TempDir(), "AtlasHub", "tasks.json")
	localData := []byte("{\"attributes\":{\"custom\":{\"tags\":[\"local\"]}},\"tasks\":[{\"name\":\"Local task\",\"total_seconds\":10,\"tag\":\"local\"}]}\n")
	if err := os.MkdirAll(filepath.Dir(tasksPath), 0o755); err != nil {
		t.Fatalf("create local tasks directory: %v", err)
	}
	if err := os.WriteFile(tasksPath, localData, 0o600); err != nil {
		t.Fatalf("write local tasks: %v", err)
	}

	backupPath, err := pullTasksFile(context.Background(), tasksPath, remote)
	if err != nil {
		t.Fatalf("pullTasksFile() error = %v", err)
	}
	if backupPath == "" {
		t.Fatal("pullTasksFile() backup path is empty")
	}
	got, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read pulled tasks: %v", err)
	}
	if string(got) != string(remoteData) {
		t.Errorf("pulled tasks = %q, want exact remote bytes %q", got, remoteData)
	}
	backup, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("read local backup: %v", err)
	}
	if string(backup) != string(localData) {
		t.Errorf("backup = %q, want original local bytes %q", backup, localData)
	}
	info, err := os.Stat(backupPath)
	if err != nil {
		t.Fatalf("stat local backup: %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o600); got != want {
		t.Errorf("backup permissions = %o, want %o", got, want)
	}
}

func TestPullTasksFileRejectsInvalidRemoteWithoutChangingLocal(t *testing.T) {
	remote := createTestRemote(t, []byte("{\n"))
	tasksPath := filepath.Join(t.TempDir(), "AtlasHub", "tasks.json")
	localData := []byte("keep local data\n")
	if err := os.MkdirAll(filepath.Dir(tasksPath), 0o755); err != nil {
		t.Fatalf("create local tasks directory: %v", err)
	}
	if err := os.WriteFile(tasksPath, localData, 0o600); err != nil {
		t.Fatalf("write local tasks: %v", err)
	}

	if _, err := pullTasksFile(context.Background(), tasksPath, remote); err == nil {
		t.Fatal("pullTasksFile() error = nil, want invalid remote tasks error")
	}
	got, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read local tasks after rejected pull: %v", err)
	}
	if string(got) != string(localData) {
		t.Errorf("local tasks after rejected pull = %q, want unchanged %q", got, localData)
	}
}

func TestPullTasksFileRejectsMissingRemoteTasksWithoutChangingLocal(t *testing.T) {
	remote := createTestRemote(t, nil)
	tasksPath := filepath.Join(t.TempDir(), "AtlasHub", "tasks.json")
	localData := []byte("keep local data\n")
	if err := os.MkdirAll(filepath.Dir(tasksPath), 0o755); err != nil {
		t.Fatalf("create local tasks directory: %v", err)
	}
	if err := os.WriteFile(tasksPath, localData, 0o600); err != nil {
		t.Fatalf("write local tasks: %v", err)
	}

	if _, err := pullTasksFile(context.Background(), tasksPath, remote); err == nil {
		t.Fatal("pullTasksFile() error = nil, want missing remote tasks error")
	}
	got, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read local tasks after rejected pull: %v", err)
	}
	if string(got) != string(localData) {
		t.Errorf("local tasks after rejected pull = %q, want unchanged %q", got, localData)
	}
}

func TestPullTasksFileWithoutLocalFileDoesNotCreateBackup(t *testing.T) {
	remoteData := []byte("{\"attributes\":{\"custom\":{\"tags\":[]}},\"tasks\":[{\"name\":\"Remote task\"}]}\n")
	remote := createTestRemote(t, remoteData)
	tasksPath := filepath.Join(t.TempDir(), "AtlasHub", "tasks.json")

	backupPath, err := pullTasksFile(context.Background(), tasksPath, remote)
	if err != nil {
		t.Fatalf("pullTasksFile() error = %v", err)
	}
	if backupPath != "" {
		t.Fatalf("backup path = %q, want empty when no local file exists", backupPath)
	}
	got, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatalf("read downloaded tasks: %v", err)
	}
	if string(got) != string(remoteData) {
		t.Errorf("downloaded tasks = %q, want exact remote bytes %q", got, remoteData)
	}
}

func createTestRemote(t *testing.T, tasksData []byte) string {
	t.Helper()
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	runTestGit(t, "", "init", "--bare", remote)

	seed := filepath.Join(root, "seed")
	runTestGit(t, "", "init", seed)
	runTestGit(t, seed, "config", "user.name", "Test")
	runTestGit(t, seed, "config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(seed, "README.md"), []byte("test repository\n"), 0o600); err != nil {
		t.Fatalf("write seed README: %v", err)
	}
	if tasksData != nil {
		if err := os.WriteFile(filepath.Join(seed, "tasks.json"), tasksData, 0o600); err != nil {
			t.Fatalf("write remote tasks: %v", err)
		}
	}
	runTestGit(t, seed, "add", ".")
	runTestGit(t, seed, "commit", "-m", "Initialize repository")
	runTestGit(t, seed, "push", remote, "HEAD:refs/heads/main")
	runTestGit(t, "", "--git-dir", remote, "symbolic-ref", "HEAD", "refs/heads/main")
	return remote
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
