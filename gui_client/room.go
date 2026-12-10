package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Room struct {
	Id          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type LookReply struct {
	Room    Room     `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	Npcs    []string `json:"npcs"`
}

func parseLook(reply string) (LookReply, error) {
	var result LookReply
	reply_content := strings.TrimPrefix(reply, "OK ")
	err := json.Unmarshal([]byte(reply_content), &result)
	return result, err
}

func clearRoom(
	room_area *fyne.Container,
) {
	room_area.RemoveAll()
}

func roomInfo(result LookReply) fyne.CanvasObject {
	room_id := widget.NewLabel(result.Room.Id)
	room_name := widget.NewLabel(result.Room.Name)
	room_description := widget.NewLabel(result.Room.Description)
	room_info := container.NewVBox(room_id, room_name, room_description)
	return room_info
}

func roomExits(
	c *client, result LookReply,
	log_content *fyne.Container, log_bar *container.Scroll,
	room_area *fyne.Container,
) fyne.CanvasObject {
	label_exits := widget.NewLabel("EXITS")
	exits_box := container.NewVBox()

	for exit, _ := range result.Room.Exits {
		bt_exit := widget.NewButton(exit, func() {
			cmd := fmt.Sprintf("MOVE %s", exit)
			err := c.send(cmd, func(reply string) {
				if strings.HasPrefix(reply, "ERR") {
					addLog(log_content, log_bar, reply)
					return
				}
				addLog(log_content, log_bar, reply)
				clearRoom(room_area)
			})
			if err != nil {
				addLog(log_content, log_bar, err.Error())
				return
			}
		})
		exits_box.Add(bt_exit)
	}

	room_exits := container.NewBorder(label_exits, nil, nil, nil, exits_box)
	return room_exits
}

func roomPlayers(result LookReply) fyne.CanvasObject {
	label_players := widget.NewLabel("PLAYERS")
	players_count := fmt.Sprintf("Room player count: %d", len(result.Players))
	label_count := widget.NewLabel(players_count)
	player_top_bar := container.NewVBox(label_players, label_count)

	players_box := container.NewVBox()
	for _, player := range result.Players {
		room_player := widget.NewLabel(player)
		players_box.Add(room_player)
	}
	room_player := container.NewBorder(player_top_bar, nil, nil, nil, players_box)
	return room_player
}

func createItem(
	c *client, item_id string,
	item_box *fyne.Container, inventory_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
	room_area *fyne.Container,
	combat_log *fyne.Container,
) fyne.CanvasObject {
	item_id_label := widget.NewLabel(item_id)
	var item *fyne.Container
	bt_take := widget.NewButton("TAKE", func() {
		err := c.send("TAKE "+item_id, func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			item_box.Remove(item)
			refreshInventory(c, inventory_box, room_area, log_content, log_bar, combat_log)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	item = container.NewBorder(nil, nil, nil, bt_take, item_id_label)
	return item
}

func roomItems(
	c *client, result LookReply,
	inventory_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
	room_area *fyne.Container, combat_log *fyne.Container,
) fyne.CanvasObject {
	label_items := widget.NewLabel("ITEMS")
	item_box := container.NewVBox()
	for _, item := range result.Items {
		room_item := createItem(
			c, item, item_box, inventory_box,
			log_content, log_bar, room_area, combat_log,
		)
		item_box.Add(room_item)
	}
	room_item := container.NewVBox(label_items, item_box)
	return room_item
}

func createNpc(
	c *client, npc_id string,
	log_content *fyne.Container, log_bar *container.Scroll,
	combat_log *fyne.Container, inventory_box *fyne.Container,
	room_area *fyne.Container,
) fyne.CanvasObject {
	npc_id_label := widget.NewLabel(npc_id)

	bt_attack := widget.NewButton("ATTACK", func() {
		err := c.send("ATTACK "+npc_id, func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			combat_log.Add(widget.NewLabel(reply))
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})

	bt_talk := widget.NewButton("TALK", func() {
		err := c.send("TALK "+npc_id, func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			addLog(log_content, log_bar, reply)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})

	bt_quest := widget.NewButton("QUEST", func() {
		err := c.send("QUEST "+npc_id, func(reply string) {
			if strings.HasPrefix(reply, "ERR") {
				addLog(log_content, log_bar, reply)
				return
			}
			addLog(log_content, log_bar, reply)
			refreshInventory(c, inventory_box, room_area, log_content, log_bar, combat_log)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})

	npc := container.NewHBox(npc_id_label, bt_talk, bt_attack, bt_quest)
	return npc
}

func roomNpcs(
	c *client, result LookReply,
	log_content *fyne.Container, log_bar *container.Scroll,
	combat_log *fyne.Container, inventory_box *fyne.Container,
	room_area *fyne.Container,
) fyne.CanvasObject {
	label_npcs := widget.NewLabel("NPCS")
	npcs_box := container.NewVBox(label_npcs)
	for _, npc := range result.Npcs {
		room_npc := createNpc(c, npc, log_content, log_bar, combat_log, inventory_box, room_area)
		npcs_box.Add(room_npc)
	}
	return npcs_box
}

func roomContent(
	c *client, result LookReply, inventory_box *fyne.Container,
	room_area *fyne.Container, log_content *fyne.Container,
	log_bar *container.Scroll, combat_log *fyne.Container,
) fyne.CanvasObject {
	room_info := roomInfo(result)
	room_exits := roomExits(c, result, log_content, log_bar, room_area)
	room_players := roomPlayers(result)
	room_items := roomItems(c, result, inventory_box, log_content, log_bar, room_area, combat_log)
	room_npcs := roomNpcs(c, result, log_content, log_bar, combat_log, inventory_box, room_area)
	room_content := container.NewVBox(
		room_info, room_exits, room_players, room_items, room_npcs,
	)
	room_bar := container.NewScroll(room_content)
	return room_bar
}

func refreshRoom(
	c *client,
	log_content *fyne.Container, log_bar *container.Scroll,
	inventory_box *fyne.Container, room_area *fyne.Container,
	combat_log *fyne.Container,
) {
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

	err := c.send("LOOK", redrawRoom)
	if err != nil {
		addLog(log_content, log_bar, err.Error())
	}
}
