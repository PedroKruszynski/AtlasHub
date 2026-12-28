package settings

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func NewScreen(window fyne.Window, onInteraction func()) (fyne.CanvasObject, error) {
	path, err := settingsFilePath()
	if err != nil {
		return nil, err
	}
	config, err := loadConfig(path)
	if err != nil {
		return nil, err
	}

	registerInteraction := func() {
		if onInteraction != nil {
			onInteraction()
		}
	}

	repositoryEntry := widget.NewEntry()
	repositoryEntry.SetPlaceHolder("https://github.com/usuario/repositorio.git")
	repositoryEntry.SetText(config.RepositoryURL)
	repositoryEntry.OnChanged = func(string) {
		registerInteraction()
	}

	repositoryStatus := widget.NewLabel(repositoryStatusText(config.RepositoryURL))
	authStatus := widget.NewLabel("Autenticação ainda não verificada.")

	saveButton := widget.NewButton("Salvar repositório", func() {
		registerInteraction()
		repositoryURL, err := validateRepositoryURL(repositoryEntry.Text)
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		if err := saveConfig(path, Config{RepositoryURL: repositoryURL}); err != nil {
			dialog.ShowError(err, window)
			return
		}
		repositoryEntry.SetText(repositoryURL)
		repositoryStatus.SetText(repositoryStatusText(repositoryURL))
	})

	authButton := widget.NewButton("Verificar autenticação do GitHub", nil)
	authButton.OnTapped = func() {
		registerInteraction()
		authButton.Disable()
		authStatus.SetText("Verificando autenticação...")

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), githubAuthTimeout)
			defer cancel()
			err := checkGitHubAuth(ctx)

			fyne.Do(func() {
				authButton.Enable()
				if err != nil {
					authStatus.SetText(fmt.Sprintf("Autenticação não confirmada: %v", err))
					return
				}
				authStatus.SetText("Autenticado no GitHub via gh.")
			})
		}()
	}

	form := widget.NewForm(
		&widget.FormItem{Text: "URL do repositório", Widget: repositoryEntry},
	)
	instructions := widget.NewLabel("Use uma URL HTTPS ou SSH do GitHub. Não inclua tokens; autentique pelo comando gh auth login.")
	instructions.Wrapping = fyne.TextWrapWord

	return container.NewVBox(
		form,
		instructions,
		repositoryStatus,
		saveButton,
		widget.NewSeparator(),
		authButton,
		authStatus,
	), nil
}

func repositoryStatusText(repositoryURL string) string {
	if repositoryURL == "" {
		return "Nenhum repositório configurado."
	}
	return "Repositório configurado: " + repositoryURL
}
