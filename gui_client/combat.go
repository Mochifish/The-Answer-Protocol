package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func fillCombat(
	c *client, combat_box *fyne.Container, combat_log *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
) {
	combat_scroll := container.NewScroll(combat_log)
	combat_scroll.SetMinSize(fyne.NewSize(0, 200))
	combat_scroll.ScrollToBottom()

	bt_defend := widget.NewButton("DEFEND", func() {
		err := c.send("DEFEND", func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			combat_log.Add(widget.NewLabel(reply))
			combat_scroll.ScrollToBottom()
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
		}
	})

	bt_flee := widget.NewButton("FLEE", func() {
		err := c.send("FLEE", func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			combat_log.Add(widget.NewLabel(reply))
			combat_scroll.ScrollToBottom()
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
		}
	})

	action_bar := container.NewHBox(bt_defend, bt_flee)
	combat_content := container.NewBorder(action_bar, nil, nil, nil, combat_scroll)
	combat_box.Add(combat_content)
}
