package tasks

import (
	"context"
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
		taskData = []byte("[]\n")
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

func runGit(ctx context.Context, directory string, args ...string) ([]byte, error) {
	gitArgs := []string{"-c", "credential.helper=!gh auth git-credential"}
	if directory != "" {
		gitArgs = append(gitArgs, "-C", directory)
	}
	gitArgs = append(gitArgs, args...)

	command := exec.CommandContext(ctx, "git", gitArgs...)
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := command.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			return output, fmt.Errorf("%s: %w", strings.Join(args, " "), err)
		}
		return output, fmt.Errorf("%s: %s: %w", strings.Join(args, " "), detail, err)
	}
	return output, nil
}
