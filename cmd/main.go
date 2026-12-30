package main

import (
	screensaver "atlasHub/internal/screens/screensaver"
	settingsScreen "atlasHub/internal/screens/settings"
	tasksScreen "atlasHub/internal/screens/tasks"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("AtlasHub")
	myWindow.Resize(fyne.NewSize(1024, 600))

	// img := canvas.NewImageFromResource(homeBackground.BackgroundPng)

	// --------------------------
	// Tela Home
	// --------------------------
	homeLabel := widget.NewLabelWithStyle(
		"\n",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	btnAuthenticator := widget.NewButton("Authenticator", func() {})
	btnTasks := widget.NewButton("Tasks", func() {})
	btnSettings := widget.NewButton("Configurações", func() {})
	btnVoltar := widget.NewButton("Voltar para Home", nil)
	bg := canvas.NewRectangle(color.NRGBA{R: 242, G: 242, B: 242, A: 1})

	homeContent := container.New(
		layout.NewStackLayout(),
		bg,
		container.NewCenter(
			container.NewPadded(homeLabel),
			container.New(
				layout.NewGridLayout(2),
				btnAuthenticator,
				btnTasks,
				btnSettings,
			),
		),
	)

	newPage := func(title string, content fyne.CanvasObject) fyne.CanvasObject {
		header := container.NewPadded(container.NewStack(
			container.NewCenter(widget.NewLabelWithStyle(
				title,
				fyne.TextAlignCenter,
				fyne.TextStyle{Bold: true},
			)),
			container.NewBorder(nil, nil, btnVoltar, nil),
		))

		return container.NewBorder(
			header,
			nil,
			nil,
			nil,
			container.NewStack(
				canvas.NewRectangle(color.NRGBA{R: 242, G: 242, B: 242, A: 1}),
				content,
			),
		)
	}

	// --------------------------
	// Tela Authenticator
	// --------------------------
	telaAuthenticatorContent := newPage("Authenticator", container.NewMax())

	var resetTimer func()
	tasksContent, closeTasksPopup, isTasksTimerRunning, err := tasksScreen.NewScreen(myWindow, func() {
		if resetTimer != nil {
			resetTimer()
		}
	})
	if err != nil {
		fmt.Println("Erro ao carregar tarefas:", err)
		return
	}

	telaTasksContent := newPage("Tasks", tasksContent)

	settingsContent, err := settingsScreen.NewScreen(myWindow, func() {
		if resetTimer != nil {
			resetTimer()
		}
	})
	if err != nil {
		fmt.Println("Erro ao carregar configurações:", err)
		return
	}
	telaSettingsContent := newPage("Configurações", settingsContent)

	// --------------------------
	// Tela de Descanso (extraída)
	// --------------------------
	var stack *fyne.Container

	descansoContent := screensaver.ScreensaverContainer(func() {
		if resetTimer != nil {
			resetTimer()
		}

		stack.Objects = []fyne.CanvasObject{homeContent}
		stack.Refresh()
	})

	resetTimer = screensaver.StartScreensaverTimer(15*time.Second, func() {
		fmt.Println("TIMEOUT DISPAROU:", time.Now())

		fyne.Do(func() {
			if isTasksTimerRunning != nil && isTasksTimerRunning() {
				resetTimer()
				return
			}
			closeTasksPopup()
			stack.Objects = []fyne.CanvasObject{descansoContent}
			stack.Refresh()
		})
	})

	resetTimer()

	// --------------------------
	// Stack principal
	// --------------------------
	stack = container.NewStack(
		homeContent,
		telaAuthenticatorContent,
		telaTasksContent,
		telaSettingsContent,
		descansoContent,
	)
	stack.Objects = []fyne.CanvasObject{homeContent}

	configureRouteButtons(
		btnAuthenticator,
		btnTasks,
		btnSettings,
		btnVoltar,
		stack,
		homeContent,
		telaAuthenticatorContent,
		telaTasksContent,
		telaSettingsContent,
		resetTimer,
	)

	myWindow.SetContent(stack)
	myWindow.ShowAndRun()
}
