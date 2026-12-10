package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	protocol "tap/tools"
	"time"
)

const MAX_HP = 100
const RESPAWN_HP = 30
const baseAttack = 10

var randNub = rand.Intn

type attackStatus struct {
	AttackerHP  int    `json:"attacker_hp"`
	TargetHP    int    `json:"target_hp"`
	Dmg         int    `json:"damage"`
	Status      string `json:"status"`
	Counter_dmg int    `json:"counter_damage"`
}

type fleeFormatReply struct {
	Status      string `json:"status"`
	Room        string `json:"room,omitempty"`
	HP          int    `json:"hp"`
	Counter_dmg int    `json:"counter_damage"`
}

type itemUseReply struct {
	Used   string `json:"used"`
	HP     int    `json:"hp"`
	Attack int    `json:"attack"`
}

type statusReply struct {
	HP      int    `json:"hp"`
	MaxHP   int    `json:"max_hp"`
	Status  string `json:"status"`
	Credits int    `json:"credits"`
	Attack  int    `json:"attack"`
}

func calculateDmg(attack int, defense int) int {
	dmg := attack + randNub(4) - defense
	if dmg < 1 {
		dmg = 1
	}
	return dmg
}

func bestAttackLocked(c *Client) int {
	best := 0
	for _, id := range c.inventory {
		if world.Items[id].Attack > best {
			best = world.Items[id].Attack
		}
	}
	return baseAttack + best + c.bonus_att
}

func counterAttack(c *Client, npc *NPC) int {
	dmg := calculateDmg(npc.Attack, 0)
	if c.defend {
		dmg = dmg / 2
		if dmg < 1 {
			dmg = 1
		}
		c.defend = false
	}
	c.hp -= dmg
	if c.hp < 0 {
		c.hp = 0
	}
	return dmg
}

func attackNPC(c *Client, txt string) (attackStatus, string, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	res := attackStatus{}
	id := findNPC(npcInRoomLocked(c.room), txt)
	if id == "" {
		return res, "", protocol.ErrNpcNotFound
	}
	npc := world.NPCs[id]
	if !npc.Enemy {
		return res, "", protocol.ErrNpcNotHostile
	}
	res.Dmg = calculateDmg(bestAttackLocked(c), npc.Defense)
	npcHP[id] -= res.Dmg
	c.combat = id

	if npcHP[id] <= 0 {
		npcHP[id] = 0
		respawn := npc.Respawn
		if respawn <= 0 {
			respawn = 30
		}
		npcRespawnTimer[id] = time.Now().Add(time.Duration(respawn) * time.Second) // DUREE A REVOIR
		c.combat = ""
		c.defend = false
		res.Status = "victory"
		for _, quest_id := range countKill(c, id) {
			logEvent("INFO", "quest_progress", map[string]string{
				"player": c.name, "quest": quest_id, "progress": questsProgress(c, quest_id)})
		}
	} else {
		res.Counter_dmg = counterAttack(c, npc)
		res.Status = "combat"
		if c.hp == 0 {
			res.Status = "defeated"
		}
	}
	res.AttackerHP = c.hp
	res.TargetHP = npcHP[id]
	return res, id, ""
}

func respawnPlayer(c *Client) {
	stateMutex.Lock()
	c.hp = RESPAWN_HP
	c.bonus_att = 0
	stateMutex.Unlock()
	old_room := c.room
	old_players, new_players := moveTo(c, world.Start)
	logEvent("INFO", "player_respawn", map[string]string{
		"player": c.name, "from": old_room, "to": world.Start})
	sendToAll(old_players, "EVT ROOM PRESENCE LEAVE "+c.name)
	sendToAll(new_players, "EVT ROOM PRESENCE ENTER "+c.name)
}

// Renvoie OK et value en JSON
func replyJSON(c *Client, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	replyCmd(c, "OK "+string(data))
}

// ATTACK <npc>
func attack(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	res, id, err := attackNPC(c, txt)
	if err != "" {
		replyCmd(c, err)
		return
	}
	replyJSON(c, res)
	result := fmt.Sprintf("damage=%d target_hp=%d counter_dmg=%d attacker_hp=%d status=%s",
		res.Dmg, res.TargetHP, res.Counter_dmg, res.AttackerHP, res.Status)
	logEvent("INFO", "fight", map[string]string{"player": c.name, "npc": id, "room": c.room, "result": result})
	sendToAll(listPlayersWithout(listPLayersInRoom(c.room), c), "EVT ROOM FIGHT "+c.name+" "+id+" "+result)

	if res.Status == "defeated" {
		respawnPlayer(c)
	}
}

// DEFEND
func defend(c *Client) {
	stateMutex.Lock()
	in_combat := c.combat != ""
	if in_combat {
		c.defend = true
	}
	stateMutex.Unlock()

	if !in_combat {
		replyCmd(c, protocol.ErrNotInCombat)
		return
	}
	replyCmd(c, `OK {"status": "defend"}`)
}

// Une chance sur deux de partir par sortie au hassard
func tryFlee(c *Client) (fleeFormatReply, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	res := fleeFormatReply{}
	if c.combat == "" || findNPC(npcInRoomLocked(c.room), c.combat) == "" {
		c.combat = ""
		return res, protocol.ErrNotInCombat
	}

	exits := []string{}
	for direct := range world.Rooms[c.room].Exits {
		exits = append(exits, direct)
	}
	sort.Strings(exits)

	if len(exits) > 0 && randNub(2) == 0 {
		direct := exits[randNub(len(exits))]
		res.Status = "fled"
		res.Room = world.Rooms[c.room].Exits[direct]
	} else {
		res.Counter_dmg = counterAttack(c, world.NPCs[c.combat])
		res.Status = "combat"
		if c.hp == 0 {
			res.Status = "defeated"
		}
	}
	res.HP = c.hp
	return res, ""
}

func flee(c *Client) {
	res, err := tryFlee(c)
	if err != "" {
		replyCmd(c, err)
		return
	}
	logEvent("INFO", "flee", map[string]string{"player": c.name, "status": res.Status})
	if res.Status == "fled" {
		old_room := c.room
		old_players, new_players := moveTo(c, res.Room)
		replyJSON(c, res)
		logEvent("INFO", "player_moved", map[string]string{"player": c.name, "from": old_room, "to": res.Room})
		sendToAll(old_players, "EVT ROOM PRESENCE LEAVE "+c.name)
		sendToAll(new_players, "EVT ROOM PRESENCE ENTER "+c.name)
		return
	}
	replyJSON(c, res)
	if res.Status == "defeated" {
		respawnPlayer(c)
	}
}

// utilise objet, objet disparait. Renvoie id objet
func useItem(c *Client, txt string) (string, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	id := findItem(c.inventory, txt)
	if id == "" {
		return "", protocol.ErrItemNotInvent
	}
	item := world.Items[id]
	if item.Heal <= 0 && item.Boost <= 0 {
		return "", protocol.ErrItemNotUsable
	}
	c.bonus_att += item.Boost
	if item.Respawn > 0 && itemSpawn(id) != "" {
		respawnItemAfterUse(id, itemSpawn(id), item.Respawn)
	}
	c.hp += item.Heal
	if c.hp > MAX_HP {
		c.hp = MAX_HP
	}
	c.inventory = removeFromList(c.inventory, id)
	return id, ""
}

// USE <item>
func useCMD(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	id, err := useItem(c, txt)
	if err != "" {
		replyCmd(c, err)
		return
	}
	stateMutex.Lock()
	hp := c.hp
	attack := bestAttackLocked(c)
	stateMutex.Unlock()
	replyJSON(c, itemUseReply{Used: id, HP: hp, Attack: attack})
	logEvent("INFO", "item_used", map[string]string{"player": c.name, "item": id, "hp": fmt.Sprint(hp)})
}

// STATUS -> OK {...}
func statusCMD(c *Client) {
	stateMutex.Lock()
	res := statusReply{HP: c.hp, MaxHP: MAX_HP, Status: "healthy", Credits: c.credits, Attack: bestAttackLocked(c)}
	if c.combat != "" && findNPC(npcInRoomLocked(c.room), c.combat) == "" {
		c.combat = ""
	}
	if c.combat != "" {
		res.Status = "combat"
	} else if c.hp < MAX_HP {
		res.Status = "injured"
	}
	stateMutex.Unlock()
	replyJSON(c, res)
}
