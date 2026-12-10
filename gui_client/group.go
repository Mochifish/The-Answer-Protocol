package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func panelCreate(
	c *client,
	log_content *fyne.Container, log_bar *container.Scroll,
) fyne.CanvasObject {
	txt_create := widget.NewLabel("Create a group")
	bt_create := widget.NewButton("CREATE", func() {
		err := c.send("GROUP CREATE", func(reply string) {
			addLog(log_content, log_bar, reply)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	panel_create := container.NewBorder(nil, nil, nil, bt_create, txt_create)
	return panel_create
}

func panelInvite(
	c *client,
	log_content *fyne.Container, log_bar *container.Scroll,
) fyne.CanvasObject {
	txt_invite := widget.NewLabel("Invite a player to current group")
	input_invite := widget.NewEntry()
	input_invite.SetPlaceHolder("Enter name...")
	bt_invite := widget.NewButton("INVITE", func() {
		err := c.send("GROUP INVITE "+input_invite.Text, func(reply string) {
			addLog(log_content, log_bar, reply)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	invite_bar := container.NewBorder(nil, nil, nil, bt_invite, input_invite)
	panel_invite := container.NewVBox(txt_invite, invite_bar)
	return panel_invite
}

func panelJoin(
	c *client,
	log_content *fyne.Container, log_bar *container.Scroll,
) fyne.CanvasObject {
	txt_join := widget.NewLabel("Join a group")
	input_join := widget.NewEntry()
	input_join.SetPlaceHolder("Enter name...")
	bt_join := widget.NewButton("JOIN", func() {
		err := c.send("GROUP JOIN "+input_join.Text, func(reply string) {
			addLog(log_content, log_bar, reply)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	join_bar := container.NewBorder(nil, nil, nil, bt_join, input_join)
	panel_join := container.NewVBox(txt_join, join_bar)
	return panel_join
}

func panelLeave(
	c *client,
	log_content *fyne.Container, log_bar *container.Scroll,
) fyne.CanvasObject {
	txt_leave := widget.NewLabel("Leave the current group")
	bt_leave := widget.NewButton("LEAVE", func() {
		err := c.send("GROUP LEAVE", func(reply string) {
			addLog(log_content, log_bar, reply)
		})
		if err != nil {
			addLog(log_content, log_bar, err.Error())
			return
		}
	})
	panel_leave := container.NewBorder(nil, nil, nil, bt_leave, txt_leave)
	return panel_leave
}

func fillGroup(
	c *client, group_box *fyne.Container,
	log_content *fyne.Container, log_bar *container.Scroll,
) {
	panel_create := panelCreate(c, log_content, log_bar)
	panel_invite := panelInvite(c, log_content, log_bar)
	panel_join := panelJoin(c, log_content, log_bar)
	panel_leave := panelLeave(c, log_content, log_bar)
	group_box.Add(panel_create)
	group_box.Add(panel_invite)
	group_box.Add(panel_join)
	group_box.Add(panel_leave)
}
