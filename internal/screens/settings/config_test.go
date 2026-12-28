package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateRepositoryURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr bool
	}{
		{name: "HTTPS", value: "https://github.com/user/repo.git", want: "https://github.com/user/repo.git"},
		{name: "SSH", value: "git@github.com:user/repo.git", want: "git@github.com:user/repo.git"},
		{name: "empty URL clears setting", value: "  ", want: ""},
		{name: "credentials in URL", value: "https://user:secret@github.com/user/repo.git", wantErr: true},
		{name: "query string", value: "https://github.com/user/repo.git?token=secret", wantErr: true},
		{name: "unsupported host", value: "https://example.com/user/repo.git", wantErr: true},
		{name: "missing repository", value: "https://github.com/user", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := validateRepositoryURL(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateRepositoryURL() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("validateRepositoryURL() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AtlasHub", "settings.json")
	want := Config{RepositoryURL: "https://github.com/user/repo.git"}

	if err := saveConfig(path, want); err != nil {
		t.Fatalf("saveConfig() error = %v", err)
	}
	got, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if got != want {
		t.Fatalf("loadConfig() = %#v, want %#v", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat settings file: %v", err)
	}
	if gotPerms, wantPerms := info.Mode().Perm(), os.FileMode(0o600); gotPerms != wantPerms {
		t.Errorf("settings file permissions = %o, want %o", gotPerms, wantPerms)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	config, err := loadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if config != (Config{}) {
		t.Fatalf("loadConfig() = %#v, want empty config", config)
	}
}

func TestSaveConfigRejectsCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := saveConfig(path, Config{RepositoryURL: "https://user:secret@github.com/user/repo.git"}); err == nil {
		t.Fatal("saveConfig() error = nil, want invalid repository URL error")
	}
}
