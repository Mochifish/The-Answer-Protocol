package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func makeTopInfoBar(
	c *client, top_left *fyne.Container, top_right *fyne.Container,
	top_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
) {
	info_bar := widget.NewLabel("")

	redrawStatus := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		info_bar.SetText(reply)
	}

	redrawWho := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		info_bar.SetText(reply)
	}

	redrawQuit := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		log_content.Add(widget.NewLabel(reply))
		log_bar.ScrollToBottom()
	}

	bt_status := widget.NewButton("STATUS", func() {
		err := c.send("STATUS", redrawStatus)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
		}
	})

	bt_who := widget.NewButton("WHO", func() {
		err := c.send("WHO", redrawWho)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
		}
	})

	bt_quit := widget.NewButton("QUIT", func() {
		err := c.send("QUIT", redrawQuit)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
		}
	})

	left := container.NewVBox(bt_status, bt_who, bt_quit)
	top_left.Add(left)

	right := container.NewStack(info_bar)
	top_right.Add(right)
}
