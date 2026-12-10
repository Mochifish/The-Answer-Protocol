package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func logContent() *fyne.Container {
	content := container.NewVBox()
	return content
}

func makeLogBar(log_content *fyne.Container) *container.Scroll {
	log_bar := container.NewVScroll(log_content)
	log_bar.SetMinSize(fyne.NewSize(0, 150))
	log_bar.ScrollToBottom()
	return log_bar
}
