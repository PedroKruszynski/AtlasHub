package tasks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"atlasHub/internal/screens/settings"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewScreen(window fyne.Window, onInteraction func()) (fyne.CanvasObject, func(), error) {
	path, err := tasksFilePath()
	if err != nil {
		return nil, nil, err
	}

	taskItems, err := loadTasks(path)
	if err != nil {
		return nil, nil, err
	}
	registerInteraction := func() {
		if onInteraction != nil {
			onInteraction()
		}
	}

	taskButtons := container.NewVBox()
	selectedTask := ""
	emptyTimerPane := container.NewCenter(widget.NewLabel("Selecione uma task"))
	timerPane := container.NewMax(emptyTimerPane)
	var timerPanel fyne.CanvasObject
	showTimerPane := func() {
		timerPane.Objects = []fyne.CanvasObject{emptyTimerPane}
		if selectedTask != "" && timerPanel != nil {
			timerPane.Objects = []fyne.CanvasObject{timerPanel}
		}
		timerPane.Refresh()
	}
	selectedTaskLabel := widget.NewLabel("Selecione uma tarefa")
	selectedTaskLabel.Alignment = fyne.TextAlignCenter
	totalTimeLabel := widget.NewLabel("Tempo total: 00:00:00")
	totalTimeLabel.Alignment = fyne.TextAlignCenter
	timer := timerState{mode: stopwatchMode}
	configuredDuration := timerDuration{}
	creditedElapsed := time.Duration(0)
	timeFields := []*widget.Label{
		widget.NewLabel("00"),
		widget.NewLabel("00"),
		widget.NewLabel("00"),
	}
	for _, field := range timeFields {
		field.Alignment = fyne.TextAlignCenter
		field.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	}
	var adjustmentButtons []*widget.Button
	timerStatus := widget.NewLabel("Parado")
	var startButton *widget.Button
	ctx, stopTicker := context.WithCancel(context.Background())
	var persistElapsed func(time.Time, bool) error
	var lastCheckpointAttempt time.Time

	updateTotalTime := func(now time.Time) {
		if selectedTask == "" {
			totalTimeLabel.SetText("Tempo total: 00:00:00")
			return
		}

		for _, task := range taskItems {
			if !strings.EqualFold(strings.TrimSpace(task.Name), strings.TrimSpace(selectedTask)) {
				continue
			}

			totalSeconds := task.TotalSeconds
			pending := int64((timer.elapsed(now) - creditedElapsed) / time.Second)
			if pending > 0 && pending <= int64(^uint64(0)>>1)-totalSeconds {
				totalSeconds += pending
			}
			totalTimeLabel.SetText("Tempo total: " + formatAccumulatedTime(totalSeconds))
			return
		}
	}

	formatDuration := func(duration time.Duration) (int, int, int) {
		totalSeconds := int64(duration / time.Second)
		return int(totalSeconds / 3600), int((totalSeconds / 60) % 60), int(totalSeconds % 60)
	}
	updateTimeFields := func(duration time.Duration) {
		hours, minutes, seconds := formatDuration(duration)
		timeFields[0].SetText(fmt.Sprintf("%02d", hours))
		timeFields[1].SetText(fmt.Sprintf("%02d", minutes))
		timeFields[2].SetText(fmt.Sprintf("%02d", seconds))
	}
	setAdjustmentEnabled := func(enabled bool) {
		for _, button := range adjustmentButtons {
			if enabled {
				button.Enable()
			} else {
				button.Disable()
			}
		}
	}
	refreshTimer := func(now time.Time) {
		if timer.mode == countdownMode && timer.running && timer.remaining(now) == 0 {
			timer.pause(now)
			setAdjustmentEnabled(true)
			if persistElapsed != nil {
				if err := persistElapsed(now, true); err != nil {
					dialog.ShowError(err, window)
				}
			}
		} else if timer.running && persistElapsed != nil && now.Sub(lastCheckpointAttempt) >= time.Minute {
			lastCheckpointAttempt = now
			if err := persistElapsed(now, false); err != nil {
				dialog.ShowError(err, window)
			}
		}
		if timer.mode == countdownMode {
			updateTimeFields(timer.remaining(now))
		} else {
			updateTimeFields(timer.elapsed(now))
		}
		if timer.running {
			timerStatus.SetText("Em andamento")
			startButton.SetText("Pausar")
		} else {
			timerStatus.SetText("Parado")
			startButton.SetText("Iniciar")
		}
		updateTotalTime(now)
	}
	resetTimer := func() error {
		now := time.Now()
		if persistElapsed != nil {
			if err := persistElapsed(now, true); err != nil {
				return err
			}
		}
		duration := configuredDuration.duration()
		timer.reset(timerModeForDuration(duration), duration)
		creditedElapsed = 0
		setAdjustmentEnabled(true)
		refreshTimer(now)
		return nil
	}
	persistElapsed = func(now time.Time, force bool) error {
		if selectedTask == "" {
			return nil
		}
		delta := timer.elapsed(now) - creditedElapsed
		if delta <= 0 {
			return nil
		}
		seconds := int64(delta / time.Second)
		if seconds == 0 || (!force && seconds < 60) {
			return nil
		}

		updatedTasks, err := addTaskTime(taskItems, selectedTask, seconds)
		if err != nil {
			return fmt.Errorf("add time to task: %w", err)
		}
		if err := saveTasks(path, updatedTasks); err != nil {
			return fmt.Errorf("save task time: %w", err)
		}
		taskItems = updatedTasks
		creditedElapsed += time.Duration(seconds) * time.Second
		updateTotalTime(now)
		return nil
	}
	makeTimeControl := func(
		unit timeUnit,
		title string,
		value *widget.Label,
		separator string,
	) fyne.CanvasObject {
		increaseButton := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() {
			registerInteraction()
			if timer.running {
				return
			}
			previous := configuredDuration
			configuredDuration.adjust(unit, 1)
			if err := resetTimer(); err != nil {
				configuredDuration = previous
				dialog.ShowError(err, window)
			}
		})
		decreaseButton := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() {
			registerInteraction()
			if timer.running {
				return
			}
			previous := configuredDuration
			configuredDuration.adjust(unit, -1)
			if err := resetTimer(); err != nil {
				configuredDuration = previous
				dialog.ShowError(err, window)
			}
		})
		adjustmentButtons = append(adjustmentButtons, increaseButton, decreaseButton)

		valueRow := container.NewStack(
			container.NewCenter(value),
			container.NewBorder(nil, nil, nil, widget.NewLabel(separator)),
		)
		return container.NewVBox(
			widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
			increaseButton,
			valueRow,
			decreaseButton,
		)
	}
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				fyne.Do(func() {
					if ctx.Err() == nil {
						refreshTimer(now)
					}
				})
			}
		}
	}()

	var refreshTasks func()
	refreshTasks = func() {
		taskButtons.Objects = nil
		for index, task := range taskItems {
			taskIndex := index
			taskName := task.Name
			selectButton := widget.NewButton(taskName, func() {
				registerInteraction()
				if taskName == selectedTask {
					return
				}
				now := time.Now()
				wasRunning := timer.running
				timer.pause(now)
				if err := persistElapsed(now, true); err != nil {
					if wasRunning && timer.start(now) {
						setAdjustmentEnabled(false)
					}
					dialog.ShowError(err, window)
					return
				}
				duration := configuredDuration.duration()
				timer.reset(timerModeForDuration(duration), duration)
				creditedElapsed = 0
				setAdjustmentEnabled(true)
				selectedTask = taskName
				selectedTaskLabel.SetText(taskName)
				refreshTimer(now)
				showTimerPane()
			})
			deleteButton := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				registerInteraction()
				dialog.ShowConfirm(
					"Excluir task",
					fmt.Sprintf("Deseja excluir a task %q?", taskName),
					func(confirmed bool) {
						registerInteraction()
						if !confirmed {
							return
						}

						updatedTasks, err := removeTaskAt(taskItems, taskIndex)
						if err != nil {
							dialog.ShowError(err, window)
							return
						}
						if err := saveTasks(path, updatedTasks); err != nil {
							dialog.ShowError(err, window)
							return
						}

						taskItems = updatedTasks
						if selectedTask == taskName {
							selectedTask = ""
							selectedTaskLabel.SetText("Selecione uma tarefa")
							configuredDuration = timerDuration{}
							timer.reset(stopwatchMode, 0)
							creditedElapsed = 0
							setAdjustmentEnabled(true)
							refreshTimer(time.Now())
							showTimerPane()
						}
						refreshTasks()
					},
					window,
				)
			})
			deleteButton.Importance = widget.DangerImportance
			taskCard := widget.NewCard(
				"",
				"",
				container.NewBorder(nil, nil, nil, deleteButton, selectButton),
			)
			taskButtons.Add(taskCard)
		}
		taskButtons.Refresh()
	}

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Nome da tarefa")
	nameEntry.OnChanged = func(string) {
		registerInteraction()
	}

	var createTaskPopup *widget.PopUp
	form := widget.NewForm(&widget.FormItem{Text: "Nome", Widget: nameEntry})
	form.SubmitText = "Criar task"
	form.CancelText = "Cancelar"
	form.OnSubmit = func() {
		registerInteraction()
		name := strings.TrimSpace(nameEntry.Text)
		if name == "" {
			dialog.ShowError(fmt.Errorf("o nome da tarefa não pode ficar vazio"), window)
			return
		}
		if taskExists(taskItems, name) {
			dialog.ShowError(fmt.Errorf("já existe uma tarefa com esse nome"), window)
			return
		}

		updatedTasks := append(append([]Task(nil), taskItems...), Task{Name: name})
		if err := saveTasks(path, updatedTasks); err != nil {
			dialog.ShowError(err, window)
			return
		}

		taskItems = updatedTasks
		nameEntry.SetText("")
		refreshTasks()
		createTaskPopup.Hide()
	}
	form.OnCancel = func() {
		registerInteraction()
		createTaskPopup.Hide()
	}
	createTaskPopup = widget.NewModalPopUp(
		container.New(
			layout.NewCustomPaddedLayout(24, 24, 24, 24),
			container.NewVBox(
				widget.NewLabelWithStyle("Nova task", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
				form,
			),
		),
		window.Canvas(),
	)

	refreshTasks()

	createTaskButton := widget.NewButton("Criar task", func() {
		registerInteraction()
		createTaskPopup.Show()
	})
	syncButton := widget.NewButtonWithIcon("Sincronizar", theme.ViewRefreshIcon(), nil)
	syncButton.OnTapped = func() {
		registerInteraction()
		config, err := settings.LoadConfig()
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		if config.RepositoryURL == "" {
			dialog.ShowError(fmt.Errorf("configure a URL do repositório nas configurações"), window)
			return
		}
		if err := persistElapsed(time.Now(), true); err != nil {
			dialog.ShowError(err, window)
			return
		}

		syncButton.Disable()
		syncButton.SetText("Enviando...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), taskSyncTimeout)
			defer cancel()
			err := pushTasksFile(ctx, path, config.RepositoryURL)

			fyne.Do(func() {
				syncButton.SetText("Sincronizar")
				syncButton.Enable()
				if err != nil {
					dialog.ShowError(err, window)
					return
				}
				dialog.ShowInformation("Sincronização concluída", "tasks.json enviado ao repositório.", window)
			})
		}()
	}
	cardContentInset := fyne.CurrentApp().Settings().Theme().Size(theme.SizeNamePadding) * 1.5
	taskActions := container.New(
		layout.NewCustomPaddedLayout(cardContentInset, cardContentInset, cardContentInset, cardContentInset),
		container.NewBorder(nil, nil, nil, syncButton, createTaskButton),
	)
	leftPane := container.NewBorder(
		taskActions,
		nil,
		nil,
		nil,
		container.NewVScroll(taskButtons),
	)
	timeControls := container.NewGridWithColumns(
		3,
		makeTimeControl(hoursUnit, "Horas", timeFields[0], ":"),
		makeTimeControl(minutesUnit, "Minutos", timeFields[1], ":"),
		makeTimeControl(secondsUnit, "Segundos", timeFields[2], ""),
	)
	startButton = widget.NewButton("Iniciar", func() {
		registerInteraction()
		now := time.Now()
		if timer.running {
			timer.pause(now)
			if err := persistElapsed(now, true); err != nil {
				dialog.ShowError(err, window)
			}
			setAdjustmentEnabled(true)
			refreshTimer(now)
			return
		}

		duration := configuredDuration.duration()
		mode := timerModeForDuration(duration)
		if timer.mode != mode || timer.duration != duration ||
			(mode == countdownMode && timer.elapsed(now) >= duration) {
			timer.reset(mode, duration)
			creditedElapsed = 0
		}
		if timer.start(now) {
			setAdjustmentEnabled(false)
		}
		refreshTimer(now)
	})
	resetButton := widget.NewButton("Reiniciar", func() {
		registerInteraction()
		if err := resetTimer(); err != nil {
			dialog.ShowError(err, window)
		}
	})
	timerPanel = container.NewPadded(container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle("Temporizador", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		selectedTaskLabel,
		totalTimeLabel,
		timeControls,
		timerStatus,
		container.NewCenter(container.NewHBox(startButton, resetButton)),
	)))
	showTimerPane()
	split := container.NewHSplit(leftPane, timerPane)
	split.SetOffset(0.35)

	window.SetOnClosed(func() {
		now := time.Now()
		timer.pause(now)
		if err := persistElapsed(now, true); err != nil {
			fmt.Printf("Erro ao salvar tempo da task: %v\n", err)
		}
		stopTicker()
		createTaskPopup.Hide()
	})
	return split, createTaskPopup.Hide, nil
}
