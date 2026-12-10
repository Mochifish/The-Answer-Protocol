package main

import (
	"strings"
)

var directions = map[string]string{
	"n": "north", "s": "south", "e": "east", "w": "west", "u": "up", "d": "down",
	"north": "north", "south": "south", "east": "east", "west": "west", "up": "up", "down": "down",
}

const user_friendly = `Commands user_friendly (shortcuts on left, RFC 42TAP on right) :
	connect <name>						CONNECT <name>
	look								LOOK
	n, s, e,w, u, d 					MOVE north, south, east, west, up, down
	move <direction>					MOVE <direction>
	i									INVENTORY
	take <item>							TAKE <item>
	drop <item>							DROP <item>
	q, quit								QUIT
	talk <npc>							TALK <npc>
	attack <npc>						ATTACK <npc>
	defend								DEFEND
	flee								FLEE
	use <item>							USE <item>
	status								STATUS
	quest <npc>							QUEST <npc>
	quests <npc>						QUESTS
	who									WHO
	group create, invite, join <name>	GROUP CREATE, INVITE, JOIN
	group leave							GROUP LEAVE
	room								CHAT ROOM
	global								CHAT GLOBAL
	gtalk								CHAT GROUP`

func translate(in string) string {
	in = strings.TrimSpace(in)
	words := strings.Fields(in)
	if len(words) == 0 {
		return ""
	}
	start := strings.ToLower(words[0])
	rest := strings.TrimSpace(in[len(words[0]):])
	direct, isDirect := directions[start]
	if isDirect && rest == "" {
		return "MOVE " + direct
	}

	switch start {
	case "move":
		return "MOVE " + rest
	case "look":
		return "LOOK"
	case "i":
		return "INVENTORY"
	case "take":
		return "TAKE " + rest
	case "room":
		return "CHAT ROOM " + rest
	case "global":
		return "CHAT GLOBAL " + rest
	case "gtalk":
		return "CHAT GROUP " + rest
	case "q", "quit":
		return "QUIT"
	}
	return in
}
