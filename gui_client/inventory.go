package main

import (
	"encoding/json"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func parseInventory(reply string) ([]string, error) {
	var inven_res []string
	reply_content := strings.TrimPrefix(reply, "OK ")
	err := json.Unmarshal([]byte(reply_content), &inven_res)
	return inven_res, err
}

func fillInventory(
	c *client, inventory_box *fyne.Container,
	room_area *fyne.Container, item_list []string,
	log_content *fyne.Container, log_bar *container.Scroll,
	combat_log *fyne.Container,
) {
	inventory_box.RemoveAll()

	redrawDrop := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		refreshInventory(c, inventory_box, room_area, log_content, log_bar, combat_log)
		refreshRoom(c, log_content, log_bar, inventory_box, room_area, combat_log)
	}

	redrawUse := func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		refreshInventory(c, inventory_box, room_area, log_content, log_bar, combat_log)
	}

	for _, item := range item_list {
		inventory_item := widget.NewLabel(item)
		bt_drop := widget.NewButton("DROP", func() {
			err := c.send("DROP "+item, redrawDrop)
			if err != nil {
				addLog(log_content, log_bar, err.Error())
			}
		})
		bt_use := widget.NewButton("USE", func() {
			err := c.send("USE "+item, redrawUse)
			if err != nil {
				addLog(log_content, log_bar, err.Error())
			}
		})
		bt_panel := container.NewHBox(bt_drop, bt_use)
		item_box := container.NewBorder(nil, nil, nil, bt_panel, inventory_item)
		inventory_box.Add(item_box)
	}
}

func refreshInventory(
	c *client, inventory_box *fyne.Container, room_area *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll, combat_log *fyne.Container,
) {
	err := c.send("INVENTORY", func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		item_list, err := parseInventory(reply)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
		fillInventory(c, inventory_box, room_area, item_list, log_content, log_bar, combat_log)
	})
	if err != nil {
		addLog(log_content, log_bar, err.Error())
	}
}
