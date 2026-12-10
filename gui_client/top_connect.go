package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func makeConnect(
	c *client,
	top_left *fyne.Container, top_right *fyne.Container,
	top_box *fyne.Container, log_content *fyne.Container,
	log_bar *container.Scroll, room_box *fyne.Container,
	chat_box *fyne.Container, list_box *fyne.Container,
	middle_left *container.Split, middle *container.Split,
) {
	input_name := widget.NewEntry()
	input_name.SetPlaceHolder("Enter name...")
	top_right.Add(input_name)

	var chat_scopes map[string]ChatScope = nil
	var bt_connect *widget.Button

	redrawOnConnect := func(reply string) {
		chat_scopes = make(map[string]ChatScope)
		top_left.RemoveAll()
		top_right.RemoveAll()
		makeTopInfoBar(c, top_left, top_right, top_box, log_content, log_bar)
		makeMiddle(
			c, room_box, chat_box, list_box,
			log_content, log_bar, chat_scopes,
		)
		addLog(log_content, log_bar, reply)
	}

	onEvent := func(reply string) {
		if chat_scopes == nil {
			addLog(log_content, log_bar, reply)
			return
		}
		switch {
		case strings.HasPrefix(reply, "EVT GLOBAL CHAT"):
			addChat(chat_scopes, "GLOBAL", reply)
		case strings.HasPrefix(reply, "EVT GROUP CHAT"):
			addChat(chat_scopes, "GROUP", reply)
		case strings.HasPrefix(reply, "EVT ROOM CHAT"):
			addChat(chat_scopes, "ROOM", reply)
		default:
			addLog(log_content, log_bar, reply)
		}
	}

	onClose := func() {
		addLog(log_content, log_bar, "Disconnected")
		clearMiddle(room_box, chat_box, list_box)
		chat_scopes = nil
		top_left.RemoveAll()
		top_right.RemoveAll()
		top_right.Add(input_name)
		top_left.Add(bt_connect)
		bt_connect.Enable()
	}

	bt_connect = widget.NewButton("CONNECT", func() {
		name := input_name.Text
		if name == "" {
			addLog(log_content, log_bar, "Name cannot be empty")
			return
		}

		bt_connect.Disable()

		cmd := fmt.Sprintf("%s %s", bt_connect.Text, name)

		onConnectReply := func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				bt_connect.Enable()
				return
			}
			redrawOnConnect(reply)
		}

		if c.connected() {
			err := c.send(cmd, onConnectReply)
			if err != nil {
				addLog(log_content, log_bar, err.Error())
				bt_connect.Enable()
			}
			return
		}

		go func() {
			err := connectGUI(c)
			fyne.Do(func() {
				if err != nil {
					addLog(log_content, log_bar, err.Error())
					bt_connect.Enable()
					return
				}

				go c.listen(onEvent, onClose)

				err := c.send(cmd, onConnectReply)
				if err != nil {
					addLog(log_content, log_bar, err.Error())
					bt_connect.Enable()
				}
			})
		}()
	})
	top_left.Add(bt_connect)
}
