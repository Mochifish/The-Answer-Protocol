package main

import (
	"strings"
	protocol "tap/tools"
)

var errorMsg = map[string]string{
	"NAME_IN_USE":           "The name is already taken",
	"NO_EXIT":               "There is no exit this way",
	"NOT_IN_GROUP":          "Player not in group",
	"ALREADY_IN_GROUP":      "Player already in group",
	"INVALID_NAME":          "invalid name(name must be 1-10 characters, letters digits)",
	"NOT_INVITED":           "Player not invited",
	"PLAYER_NOT_FOUND":      "This player was not found",
	"NOT_GROUP_LEADER":      "Only group leader can ",
	"ITEM_NOT_FOUND":        "Didn't find this item",
	"ITEM_NOT_IN_INVENTORY": "Dont have this item in inventory",
	"NPC_NOT_FOUND":         "This npc isn't here",
	"NPC_NOT_ENEMY":         "This not an enemy",
	"ALREADY_CONNECTED":     "Player already connected",
	"BAD_REQUEST":           "Wrong arguments('help')",
	"NOT_IN_COMBAT":         "Player is not fighting",
	"NO_QUEST_AVAILABLE":    "There isn't any quest available",
	"LINE_TOO_LONG":         "The line is too long",
	"UNKNOWN_COMMAND":       "Unknown command",
}

func formatError(err string) string {
	words := strings.Fields(err)
	if len(words) >= 2 && errorMsg[words[1]] != "" {
		return "[ERROR] " + errorMsg[words[1]] + " (" + err + ")"
	}
	return "[ERROR] " + err
}

func formatEvent(evt string) string {
	words := strings.Fields(evt)
	if len(words) < 2 {
		return "* " + evt
	}
	if words[1] == "CHAT" && len(words) >= 3 {
		prefix := words[0] + " CHAT " + words[2]
		msg := strings.TrimSpace(strings.TrimPrefix(evt, prefix))
		return "[" + strings.ToLower(words[0]) + "] " + words[2] + ": " + msg
	}
	last := words[len(words)-1]
	switch strings.Join(words[:len(words)-1], " ") {
	case "ROOM PRESENCE ENTER":
		return "* " + last + " enters"
	case "ROOM PRESENCE LEAVE":
		return "* " + last + " leaves"
	case "GROUP INVITE":
		return "* " + last + " invites you to group"
	case "GROUP JOIN":
		return "* " + last + " joins group"
	case "GROUP LEAVE":
		return "* " + last + " leaves group"
	}
	if words[0] == "ROOM" && words[1] == "COMBAT" && len(words) >= 4 {
		return "* " + words[2] + " fights " + words[3] + ": " + strings.Join(words[4:], " ")
	}
	if words[0] == "STATS" {
		return "* " + strings.Replace(words[1], "players=", "players online: ", 1)
	}
	return "* " + evt
}

func formatAnswer(cmd string, data string) string {
	switch cmd {
	case "CONNECT":
		return "WELCOME !"
	case "QUIT":
		return "GOODBYE !"
	case "LOOK":
		return formatLook(data)
	case "WHO":
		return formatWho(data)
	case "INVENTORY":
		return formatInventory(data)
	case "TALK":
		return formatTalk(data)
	case "USE":
		return formatUse(data)
	case "ATTACK":
		return formatAttack(data)
	case "DEFEND":
		return "You cover ! Next hit deals less damages"
	case "STATUS":
		return formatStatus(data)
	case "FLEE":
		return formatFlee(data)
	case "MOVE":
		return "You move to " + strings.TrimPrefix(data, "room=")
	case "GROUP":
		return formatGroup(data)
	case "TAKE":
		return "You take " + strings.TrimPrefix(data, "taken=")
	case "DROP":
		return "You drop " + strings.TrimPrefix(data, "dropped=")
	case "QUEST":
		return formatQuest(data)
	case "QUESTS":
		return formatQuests(data)
	}
	return data
}

func formatLine(cmd string, line string) string {
	if line == protocol.INIT_GREETING {
		return "Server ready (" + strings.TrimPrefix(line, "OK hello") + ")"
	}
	if strings.HasPrefix(line, "ERR ") {
		return formatError(line[4:])
	}
	if strings.HasPrefix(line, "EVT") {
		return formatEvent(line[4:])
	}
	if line == "OK" {
		return ""
	}
	if strings.HasPrefix(line, "OK") {
		return formatAnswer(cmd, line[3:])
	}
	return line
}
