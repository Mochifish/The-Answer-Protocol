package main

import (
	"encoding/json"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type QuestsReply struct {
	Id       string `json:"quest_id"`
	Status   string `json:"status"`
	Progress string `json:"progress"`
}

func parseQuests(reply string) ([]QuestsReply, error) {
	var quests_res []QuestsReply
	reply_content := strings.TrimPrefix(reply, "OK ")
	err := json.Unmarshal([]byte(reply_content), &quests_res)
	return quests_res, err
}

func fillQuests(
	c *client, quests_box *fyne.Container, quests_res []QuestsReply,
	log_content *fyne.Container, log_bar *container.Scroll,
) {
	quests_box.RemoveAll()

	txt_refresh := widget.NewLabel("Click to refresh")
	bt_refresh := widget.NewButton("REFRESH", func() {
		refreshQuests(c, quests_box, log_content, log_bar)
	})
	refresh_bar := container.NewBorder(nil, nil, nil, bt_refresh, txt_refresh)
	quests_box.Add(refresh_bar)

	for _, q := range quests_res {
		id := widget.NewLabel(q.Id)
		status := widget.NewLabel(q.Status)
		progress := widget.NewLabel(q.Progress)
		quest_panel := container.NewVBox(id, status, progress)
		quests_box.Add(quest_panel)
	}
}

func refreshQuests(
	c *client, quests_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
) {
	err := c.send("QUESTS", func(reply string) {
		if strings.HasPrefix(reply, "ERR") {
			addLog(log_content, log_bar, reply)
			return
		}
		quests_res, err := parseQuests(reply)
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
		fillQuests(c, quests_box, quests_res, log_content, log_bar)
	})
	if err != nil {
		addLog(log_content, log_bar, err.Error())
	}
}
