package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func configureRouteButtons(
	authenticatorButton *widget.Button,
	tasksButton *widget.Button,
	backButton *widget.Button,
	stack *fyne.Container,
	homePage fyne.CanvasObject,
	authenticatorPage fyne.CanvasObject,
	tasksPage fyne.CanvasObject,
	resetTimer func(),
) {
	navigateTo := func(page fyne.CanvasObject) {
		resetTimer()
		stack.Objects = []fyne.CanvasObject{page}
		stack.Refresh()
	}

	authenticatorButton.OnTapped = func() {
		navigateTo(authenticatorPage)
	}

	tasksButton.OnTapped = func() {
		navigateTo(tasksPage)
	}

	backButton.OnTapped = func() {
		navigateTo(homePage)
	}
}
