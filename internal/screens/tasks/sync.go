package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const taskSyncTimeout = 2 * time.Minute

func pushTasksFile(ctx context.Context, tasksPath, repositoryURL string) error {
	taskData, err := os.ReadFile(tasksPath)
	if errors.Is(err, os.ErrNotExist) {
		taskData, err = marshalTaskStore(newTaskStore())
		if err != nil {
			return fmt.Errorf("encode empty task store: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("read tasks file: %w", err)
	}

	tempDir, err := os.MkdirTemp(filepath.Dir(tasksPath), ".atlashub-sync-*")
	if err != nil {
		return fmt.Errorf("create temporary sync directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	repositoryDir := filepath.Join(tempDir, "repository")
	if _, err := runGit(ctx, "", "clone", "--", repositoryURL, repositoryDir); err != nil {
		return fmt.Errorf("clone GitHub repository: %w", err)
	}
	if err := os.WriteFile(filepath.Join(repositoryDir, "tasks.json"), taskData, 0o600); err != nil {
		return fmt.Errorf("write tasks in cloned repository: %w", err)
	}
	if _, err := runGit(ctx, repositoryDir, "add", "--", "tasks.json"); err != nil {
		return fmt.Errorf("stage tasks file: %w", err)
	}

	_, err = runGit(ctx, repositoryDir, "diff", "--cached", "--quiet", "--", "tasks.json")
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
			return fmt.Errorf("check staged tasks: %w", err)
		}
		if _, err := runGit(
			ctx,
			repositoryDir,
			"-c", "user.name=AtlasHub",
			"-c", "user.email=atlashub@users.noreply.github.com",
			"commit", "-m", "Sync tasks from AtlasHub",
		); err != nil {
			return fmt.Errorf("commit tasks file: %w", err)
		}
	}

	if _, err := runGit(ctx, repositoryDir, "push", "-u", "origin", "HEAD"); err != nil {
		return fmt.Errorf("push tasks file: %w", err)
	}
	return nil
}

func pullTasksFile(ctx context.Context, tasksPath, repositoryURL string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(tasksPath), 0o755); err != nil {
		return "", fmt.Errorf("create task directory: %w", err)
	}
	tempDir, err := os.MkdirTemp(filepath.Dir(tasksPath), ".atlashub-sync-*")
	if err != nil {
		return "", fmt.Errorf("create temporary sync directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	repositoryDir := filepath.Join(tempDir, "repository")
	if _, err := runGit(ctx, "", "clone", "--", repositoryURL, repositoryDir); err != nil {
		return "", fmt.Errorf("clone GitHub repository: %w", err)
	}
	remoteData, err := runGit(ctx, repositoryDir, "show", "HEAD:tasks.json")
	if err != nil {
		return "", fmt.Errorf("read tasks from cloned repository: %w", err)
	}
	if err := validateTaskStoreData(remoteData); err != nil {
		return "", err
	}

	backupPath, err := backupTasksFile(tasksPath)
	if err != nil {
		return "", err
	}
	if err := replaceTasksFile(tasksPath, remoteData); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

func validateTaskStoreData(data []byte) error {
	var store TaskStore
	if err := json.Unmarshal(data, &store); err != nil {
		return fmt.Errorf("decode remote tasks file: %w", err)
	}
	if store.Tasks == nil || store.Attributes.Custom.Tags == nil {
		return fmt.Errorf("remote tasks file is missing tasks or attributes.custom.tags arrays")
	}
	return nil
}

func backupTasksFile(tasksPath string) (string, error) {
	data, err := os.ReadFile(tasksPath)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read local tasks before backup: %w", err)
	}

	backup, err := os.CreateTemp(filepath.Dir(tasksPath), filepath.Base(tasksPath)+".backup-*")
	if err != nil {
		return "", fmt.Errorf("create local tasks backup: %w", err)
	}
	backupPath := backup.Name()
	if err := backup.Chmod(0o600); err != nil {
		backup.Close()
		os.Remove(backupPath)
		return "", fmt.Errorf("protect local tasks backup: %w", err)
	}
	if _, err := backup.Write(data); err != nil {
		backup.Close()
		os.Remove(backupPath)
		return "", fmt.Errorf("write local tasks backup: %w", err)
	}
	if err := backup.Sync(); err != nil {
		backup.Close()
		os.Remove(backupPath)
		return "", fmt.Errorf("sync local tasks backup: %w", err)
	}
	if err := backup.Close(); err != nil {
		os.Remove(backupPath)
		return "", fmt.Errorf("close local tasks backup: %w", err)
	}
	return backupPath, nil
}

func replaceTasksFile(tasksPath string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(tasksPath), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary task file: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("protect downloaded tasks file: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write downloaded tasks file: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync downloaded tasks file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close downloaded tasks file: %w", err)
	}
	if err := os.Rename(tempPath, tasksPath); err != nil {
		return fmt.Errorf("replace local tasks file: %w", err)
	}
	return nil
}

func runGit(ctx context.Context, directory string, args ...string) ([]byte, error) {
	gitArgs := []string{"-c", "credential.helper=!gh auth git-credential"}
	if directory != "" {
		gitArgs = append(gitArgs, "-C", directory)
	}
	gitArgs = append(gitArgs, args...)

	command := exec.CommandContext(ctx, "git", gitArgs...)
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var output bytes.Buffer
	var errorOutput bytes.Buffer
	command.Stdout = &output
	command.Stderr = &errorOutput
	err := command.Run()
	if err != nil {
		detail := strings.TrimSpace(errorOutput.String())
		if detail == "" {
			detail = strings.TrimSpace(output.String())
		}
		if detail == "" {
			return output.Bytes(), fmt.Errorf("%s: %w", strings.Join(args, " "), err)
		}
		return output.Bytes(), fmt.Errorf("%s: %s: %w", strings.Join(args, " "), detail, err)
	}
	return output.Bytes(), nil
}
