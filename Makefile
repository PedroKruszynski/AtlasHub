.PHONY: run build build-linux build-windows

FYNE_CROSS = go run github.com/fyne-io/fyne-cross@latest
FYNE_APP_ID ?= com.github.pedrokruszynski.atlashub

run:
	go run ./cmd

build: build-linux build-windows

build-linux:
	$(FYNE_CROSS) linux --pull -arch=amd64 -app-id $(FYNE_APP_ID) ./cmd

build-windows:
	$(FYNE_CROSS) windows -arch=amd64 -app-id $(FYNE_APP_ID) ./cmd
