.PHONY: all tui fyne wails test clean

all: tui fyne

tui:
	go build -o bin/whisper-tui ./cmd/whisper-tui

fyne:
	go build -o bin/whisper-fyne ./cmd/whisper-fyne

wails:
	cd cmd/whisper-wails && wails build

test:
	go test ./...

clean:
	rm -rf bin cmd/whisper-wails/build
