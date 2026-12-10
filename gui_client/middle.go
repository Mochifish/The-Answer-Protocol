package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func makeMiddleLeft(
	c *client,
	room_box *fyne.Container, chat_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
	inventory_box *fyne.Container, chat_scopes map[string]ChatScope,
	room_area *fyne.Container, combat_log *fyne.Container,
) {
	label_room := widget.NewLabel("ROOM")

	redrawRoom := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		result, err := parseLook(reply)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
		room_area.Objects = []fyne.CanvasObject{roomContent(c, result, inventory_box, room_area, log_content, log_bar, combat_log)}
		room_area.Refresh()
	}

	bt_look := widget.NewButton("LOOK", func() {
		err := c.send("LOOK", redrawRoom)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	room_top_bar := container.NewBorder(nil, nil, nil, bt_look, label_room)
	room_box.Add(container.NewBorder(room_top_bar, nil, nil, nil, room_area))
	makeChat(c, chat_box, log_content, log_bar, chat_scopes)
}

func makeMiddle(
	c *client, room_box *fyne.Container,
	chat_box *fyne.Container, list_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
	chat_scopes map[string]ChatScope,
) {
	room_area := container.NewStack()
	inventory_box := container.NewVBox()
	quests_box := container.NewVBox()
	group_box := container.NewVBox()
	combat_box := container.NewVBox()
	combat_log := container.NewVBox()
	makeMiddleLeft(c, room_box, chat_box, log_content, log_bar, inventory_box, chat_scopes, room_area, combat_log)
	acc := widget.NewAccordion(
		widget.NewAccordionItem("Inventory", inventory_box),
		widget.NewAccordionItem("Quest", quests_box),
		widget.NewAccordionItem("Combat", combat_box),
		widget.NewAccordionItem("Group", group_box),
	)
	refreshInventory(c, inventory_box, room_area, log_content, log_bar, combat_log)
	refreshQuests(c, quests_box, log_content, log_bar)
	fillCombat(c, combat_box, combat_log, log_content, log_bar)
	fillGroup(c, group_box, log_content, log_bar)

	acc.MultiOpen = true
	list_box.Add(acc)
}

func clearMiddle(
	room_box *fyne.Container, chat_box *fyne.Container, list_box *fyne.Container,
) {
	room_box.RemoveAll()
	chat_box.RemoveAll()
	list_box.RemoveAll()
}
