package main

import (
	"strings"
	"time"
)

var roomItems = map[string][]string{}

func initItems() {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	roomItems = map[string][]string{}
	for id, room := range world.Rooms {
		roomItems[id] = append([]string{}, room.Items...)
	}
}

// cherche item dans liste d'ids
func findItem(list []string, txt string) string {
	for _, id := range list {
		item := world.Items[id]
		if strings.EqualFold(id, txt) || strings.EqualFold(strings.TrimPrefix(id, "item."), txt) ||
			strings.EqualFold(item.Name, txt) {
			return id
		}
	}
	return ""
}

// retourne copie des items dans la salle
func itemsInRoom(room string) []string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	return append([]string{}, roomItems[room]...)
}

// retourne inventaire
func itemInInventory(c *Client) []string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	return append([]string{}, c.inventory...)
}

// enleve item de la list selon son id
func removeFromList(list []string, id string) []string {
	res := []string{}
	for _, o := range list {
		if o != id {
			res = append(res, o)
		}
	}
	return res
}

// deplace item de la salle dasn inventaire
func takeItem(c *Client, txt string) string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	id := findItem(roomItems[c.room], txt)
	if id == "" {
		return ""
	}
	roomItems[c.room] = removeFromList(roomItems[c.room], id)
	c.inventory = append(c.inventory, id)
	return id
}

func dropItem(c *Client, txt string) string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	id := findItem(c.inventory, txt)
	if id == "" {
		return ""
	}
	c.inventory = removeFromList(c.inventory, id)
	roomItems[c.room] = append(roomItems[c.room], id)
	return id
}

// pose tous les items dans la salle a la deconnexion
func dropAllItems(c *Client) []string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	dropped := c.inventory
	roomItems[c.room] = append(roomItems[c.room], dropped...)
	c.inventory = []string{}
	return dropped
}

func respawnItemAfterUse(id string, room string, delay int) {
	time.AfterFunc(time.Duration(delay)*time.Second, func() {
		stateMutex.Lock()
		roomItems[room] = append(roomItems[room], id)
		stateMutex.Unlock()
		logEvent("INFO", "item_respwan", map[string]string{"item": id, "room": room})
	})
}
