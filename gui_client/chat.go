package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type ChatScope struct {
	Name   string
	Box    *fyne.Container
	Scroll *container.Scroll
}

func makeChat(
	c *client, chat_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
	chat_scopes map[string]ChatScope,
) {
	tabs := container.NewAppTabs()
	for _, name := range []string{"GROUP", "ROOM", "GLOBAL"} {
		box := container.NewVBox()
		scroll := container.NewVScroll(box)
		chat_scopes[name] = ChatScope{name, box, scroll}
		tabs.Append(container.NewTabItem(name, scroll))
	}

	input := widget.NewEntry()
	input.SetPlaceHolder("Enter text...")

	send := func() {
		if input.Text == "" {
			return
		}
		scope := strings.ToUpper(tabs.Selected().Text)
		cmd := fmt.Sprintf("CHAT %s %s", scope, input.Text)
		err := c.send(cmd, func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
		input.SetText("")
	}

	bt_send := widget.NewButton("SEND", send)
	chat_entry_bar := container.NewBorder(nil, nil, nil, bt_send, input)
	chat_box.Add(container.NewBorder(nil, chat_entry_bar, nil, nil, tabs))
}
