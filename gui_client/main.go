package main

import (
	"net"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

type pendingCmd struct {
	cmd     string
	onReply func(reply string)
}

type client struct {
	conn         net.Conn
	pendingMutex sync.Mutex
	pending      []pendingCmd
}

func main() {
	a := app.New()
	w := a.NewWindow("TAP")

	var c client

	log_content := logContent()
	log_bar := makeLogBar(log_content)

	top_left := container.NewStack()
	top_right := container.NewStack()
	top_box := container.NewBorder(nil, nil, top_left, nil, top_right)

	room_box := container.NewStack()
	chat_box := container.NewStack()
	list_box := container.NewStack()
	middle_left := container.NewHSplit(room_box, chat_box)
	middle := container.NewHSplit(middle_left, list_box)

	makeConnect(
		&c, top_left, top_right, top_box, log_content, log_bar, room_box, chat_box, list_box, middle_left, middle,
	)

	content := container.NewBorder(top_box, log_bar, nil, nil, middle)

	w.SetContent(content)
	w.Resize(fyne.NewSize(800, 500))
	w.ShowAndRun()
}
