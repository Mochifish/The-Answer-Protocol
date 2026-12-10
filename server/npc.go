package main

import (
	"strings"
	protocol "tap/tools"
	"time"
)

var npcHP = map[string]int{}
var npcRespawnTimer = map[string]time.Time{}
var npcTalkCount = map[string]int{}

func initNPCs() {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	npcHP = map[string]int{}
	npcRespawnTimer = map[string]time.Time{}
	npcTalkCount = map[string]int{}
	for id, npc := range world.NPCs {
		npcHP[id] = npc.HP
	}
}

// dit si npc vivant. verifie si timer finit
func npcAlive(id string) bool {
	until, dead := npcRespawnTimer[id]
	if !dead {
		return true
	}
	if time.Now().Before(until) {
		return false
	}
	delete(npcRespawnTimer, id)
	npcHP[id] = world.NPCs[id].HP
	return true
}

// mutex deja verouille
func npcInRoomLocked(room string) []string {
	npcs := []string{}
	for _, id := range world.Rooms[room].Npcs {
		if npcAlive(id) {
			npcs = append(npcs, id)
		}
	}
	return npcs
}

func npcInRoom(room string) []string {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	return npcInRoomLocked(room)
}

func findNPC(npcs []string, txt string) string {
	for _, id := range npcs {
		npc := world.NPCs[id]
		if strings.EqualFold(id, txt) || strings.EqualFold(strings.TrimPrefix(id, "npc."), txt) ||
			strings.EqualFold(npc.Name, txt) {
			return id
		}
	}
	return ""
}

// renvoie npc dialogues (fait tourner dialogues)
func npcTalk(c *Client, txt string) (string, string, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	id := findNPC(npcInRoomLocked(c.room), txt)
	if id == "" {
		return "", "", protocol.ErrNpcNotFound
	}
	l := world.NPCs[id].Dialogue
	if len(l) == 0 {
		return id, "...", ""
	}
	dial := l[npcTalkCount[id]%len(l)]
	npcTalkCount[id]++
	return id, dial, ""
}

// TALK <npc>
func talkCMD(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}

	id, dalogue, err := npcTalk(c, txt)
	if err != "" {
		replyCmd(c, err)
		return
	}
	replyCmd(c, "OK "+dalogue)
	logEvent("INFO", "npc_talk", map[string]string{"player": c.name, "npc": id})
}
