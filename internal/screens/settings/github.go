package settings

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

const githubAuthTimeout = 5 * time.Second

func checkGitHubAuth(ctx context.Context) error {
	ghPath, err := exec.LookPath("gh")
	if err != nil {
		return fmt.Errorf("GitHub CLI (gh) não encontrado no PATH")
	}

	command := exec.CommandContext(ctx, ghPath, "auth", "status", "--hostname", "github.com")
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("verificação da autenticação excedeu %s", githubAuthTimeout)
		}
		return fmt.Errorf("gh auth status falhou: %w", err)
	}
	return nil
}
