package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	protocol "tap/tools"
	"unicode"
)

type lookRoom struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type lookReply struct {
	Room    lookRoom `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

// verifie si player name a moins de 10 caracteres et est compose de lettres et nb
func validName(name string) bool {
	s := []rune(name)
	if len(s) < 1 || len(s) > 10 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// CONNECT <name>
func connectCMD(c *Client, name string) {
	if c.name != "" {
		replyCmd(c, protocol.ErrAlreadyConnected)
		return
	}
	if !validName(name) {
		replyCmd(c, protocol.ErrInvalidName)
		return
	}
	if !setName(name, c) {
		replyCmd(c, protocol.ErrNameUsed)
		return
	}

	who_in_room := listPlayersWithout(listPLayersInRoom(c.room), c)
	replyCmd(c, "OK connected")
	logEvent("INFO", "player_connected", map[string]string{"ip": c.ip, "player": name, "room": c.room})
	sendToAll(who_in_room, "EVT ROOM PRESENCE ENTER "+c.name)
	eventStats()
}

// LOOK
func lookCMD(c *Client) {
	room := world.Rooms[c.room]
	res := lookReply{
		Room:    lookRoom{ID: room.Id, Name: room.Name, Description: room.Description, Exits: room.Exits},
		Players: []string{},
		Items:   itemsInRoom(c.room),
		NPCs:    npcInRoom(c.room),
	}
	if res.Room.Exits == nil {
		res.Room.Exits = map[string]string{}
	}
	for _, o := range listPLayersInRoom(c.room) {
		res.Players = append(res.Players, o.name)
	}
	sort.Strings(res.Players)

	data, err := json.Marshal(res)
	if err != nil {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	replyCmd(c, "OK "+string(data))

}

// MOVE <directions>
func moveCMD(c *Client, args string) {
	if args == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	direct := strings.ToLower(args)
	old_room := c.room
	new_room, found := world.Rooms[old_room].Exits[direct]
	if !found {
		replyCmd(c, protocol.ErrNoExit)
		return
	}
	old_players, new_players := moveTo(c, new_room)
	replyCmd(c, "OK room="+new_room)
	logEvent("INFO", "player_moved", map[string]string{"player": c.name, "from": old_room, "to": new_room})
	sendToAll(old_players, "EVT ROOM PRESENCE LEAVE "+c.name)
	sendToAll(new_players, "EVT ROOM PRESENCE ENTER "+c.name)
}

// WHO
func whoCMD(c *Client) {
	replyCmd(c, fmt.Sprintf("OK players=%d", len(listPlayersConnected())))
}

// CHAT <GLOBAL/ROOM/GROUP>
func chatCMD(c *Client, args string) {
	scope, msg, _ := strings.Cut(args, " ")
	scope = strings.ToUpper(scope)
	msg = cleanText(msg)
	if msg == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	switch scope {
	case "GLOBAL":
		replyCmd(c, "OK")
		sendToAll(listPlayersConnected(), "EVT GLOBAL CHAT "+c.name+" "+msg)
	case "ROOM":
		replyCmd(c, "OK")
		sendToAll(listPLayersInRoom(c.room), "EVT ROOM CHAT "+c.name+" "+msg)
	case "GROUP":
		members := memberGroup(c)
		if members == nil {
			replyCmd(c, protocol.ErrNotInGroup)
			return
		}
		replyCmd(c, "OK")
		sendToAll(members, "EVT GROUP CHAT "+c.name+" "+msg)
	default:
		replyCmd(c, protocol.ErrBadRequest)
	}
}

// TAKE <item>
func takeCMD(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	id := takeItem(c, txt)
	if id == "" {
		replyCmd(c, protocol.ErrItemNotFound)
		return
	}
	replyCmd(c, "OK taken="+id)
	logEvent("INFO", "item_taken", map[string]string{"player": c.name, "item": id, "room": c.room})
}

// DROP <item>
func dropCMD(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	id := dropItem(c, txt)
	if id == "" {
		replyCmd(c, protocol.ErrItemNotInvent)
		return
	}
	replyCmd(c, "OK dropped="+id)
	logEvent("INFO", "item_dropped", map[string]string{"player": c.name, "item": id, "room": c.room})
}

// INVENTORY
func inventoryCMD(c *Client) {
	data, err := json.Marshal(itemInInventory(c))
	if err != nil {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	replyCmd(c, "OK "+string(data))
}

// nettoie text
func cleanText(txt string) string {
	res := ""
	for _, t := range txt {
		if t >= 32 && t != 127 {
			res += string(t)
		}
	}
	return strings.TrimSpace(res)
}

// enleve espaces
func cleanName(txt string) string {
	return strings.Join(strings.Fields(txt), " ")
}

// lit ligne, trouve commande et appelle la bonne fonction
func readLine(c *Client, line string) bool {
	cmd, args, _ := strings.Cut(line, " ")
	cmd = strings.ToUpper(cmd)
	args = strings.TrimSpace(args)
	logEvent("INFO", "command", map[string]string{
		"ip":     c.ip,
		"player": c.name,
		"cmd":    cmd,
		"args":   args,
	})
	if cmd == "QUIT" {
		replyCmd(c, "OK bye")
		return false
	}
	if cmd == "CONNECT" {
		connectCMD(c, args)
		return true
	}
	if c.name == "" {
		replyCmd(c, protocol.ErrNotAuthentificated)
		return true
	}

	switch cmd {
	case "WHO":
		whoCMD(c)
	case "LOOK":
		lookCMD(c)
	case "MOVE":
		moveCMD(c, args)
	case "TAKE":
		takeCMD(c, args)
	case "DROP":
		dropCMD(c, args)
	case "INVENTORY":
		inventoryCMD(c)
	case "GROUP":
		groupCMD(c, args)
	case "TALK":
		talkCMD(c, args)
	case "ATTACK":
		attack(c, args)
	case "DEFEND":
		defend(c)
	case "FLEE":
		flee(c)
	case "USE":
		useCMD(c, args)
	case "STATUS":
		statusCMD(c)
	case "CHAT":
		chatCMD(c, args)
	case "QUEST":
		questNPC(c, args)
	case "QUESTS":
		questsCMD(c)
	default:
		replyCmd(c, protocol.ErrUnknownCmd)
	}
	return true
}
