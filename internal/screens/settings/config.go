package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	RepositoryURL string `json:"repository_url"`
}

func LoadConfig() (Config, error) {
	path, err := settingsFilePath()
	if err != nil {
		return Config{}, err
	}
	return loadConfig(path)
}

func validateRepositoryURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	repositoryPath := ""
	if strings.HasPrefix(value, "git@github.com:") {
		repositoryPath = strings.TrimPrefix(value, "git@github.com:")
	} else {
		parsed, err := url.Parse(value)
		if err != nil || parsed.Scheme != "https" || parsed.Host != "github.com" ||
			parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery ||
			parsed.Fragment != "" || parsed.RawPath != "" {
			return "", fmt.Errorf("informe uma URL HTTPS ou SSH válida do GitHub, sem credenciais")
		}
		repositoryPath = strings.TrimPrefix(parsed.EscapedPath(), "/")
	}

	parts := strings.Split(repositoryPath, "/")
	if len(parts) != 2 || !validGitHubSegment(parts[0]) {
		return "", fmt.Errorf("informe uma URL HTTPS ou SSH válida do GitHub, sem credenciais")
	}
	repository := strings.TrimSuffix(parts[1], ".git")
	if !validGitHubSegment(repository) {
		return "", fmt.Errorf("informe uma URL HTTPS ou SSH válida do GitHub, sem credenciais")
	}

	return value, nil
}

func validGitHubSegment(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') && char != '-' && char != '_' && char != '.' {
			return false
		}
	}
	return true
}

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("ler configurações: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("decodificar configurações: %w", err)
	}
	repositoryURL, err := validateRepositoryURL(config.RepositoryURL)
	if err != nil {
		return Config{}, fmt.Errorf("URL do repositório salva é inválida: %w", err)
	}
	config.RepositoryURL = repositoryURL
	return config, nil
}

func saveConfig(path string, config Config) error {
	repositoryURL, err := validateRepositoryURL(config.RepositoryURL)
	if err != nil {
		return err
	}
	config.RepositoryURL = repositoryURL

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar configurações: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("criar diretório de configurações: %w", err)
	}

	file, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("criar arquivo temporário de configurações: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("proteger arquivo de configurações: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("gravar configurações: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sincronizar configurações: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("fechar configurações: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("substituir configurações: %w", err)
	}

	return nil
}

func settingsFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("localizar diretório de configurações do usuário: %w", err)
	}
	return filepath.Join(configDir, "AtlasHub", "settings.json"), nil
}
