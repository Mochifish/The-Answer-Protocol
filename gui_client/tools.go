package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func addLog(
	log_content *fyne.Container,
	log_bar *container.Scroll,
	log_message string,
) {
	log_content.Add(widget.NewLabel(log_message))
	log_bar.ScrollToBottom()
}

func addChat(chat_scopes map[string]ChatScope, scope string, reply string) {
	s := chat_scopes[scope]
	s.Box.Add(widget.NewLabel(reply))
	s.Scroll.ScrollToBottom()
}
