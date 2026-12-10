package main

import (
	"fmt"
	"sort"
	protocol "tap/tools"
	"time"
)

type QuestPorgress struct {
	status   string
	kills    int
	finished int64
}

type QuestReplyFormat struct {
	Quest_ID    string `json:"quest_id"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
	Progress    string `json:"progress"`
}

type QuestLineReply struct {
	Quest_id string `json:"quest_id"`
	Status   string `json:"status"`
	Progress string `json:"progress"`
}

func questID() []string {
	ids := []string{}
	for i := range world.Quests {
		ids = append(ids, i)
	}
	sort.Strings(ids)
	return ids
}

// dit si joeur porte objet (avec mutex deja verouille)
func gotItemLocked(c *Client, item_id string) bool {
	for _, id := range c.inventory {
		if id == item_id {
			return true
		}
	}
	return false
}

// renvoie salle de depart d'un item
func itemSpawn(item_id string) string {
	for room_id, room := range world.Rooms {
		for _, id := range room.Items {
			if id == item_id {
				return room_id
			}
		}
	}
	return ""
}

// renvoie progression
func questsProgress(c *Client, quest_id string) string {
	q := world.Quests[quest_id]
	prog := c.quest[quest_id]
	if prog != nil && prog.status == "completed" {
		return fmt.Sprintf("%d/%d", q.Count, q.Count)
	}
	done := 0
	if q.Type == "fetch" && gotItemLocked(c, q.Target_id) {
		done = 1
	}
	if q.Type == "kill" && prog != nil {
		done = prog.kills
	}
	if done > q.Count {
		done = q.Count
	}
	return fmt.Sprintf("%d/%d", done, q.Count)
}

func countKill(c *Client, npc_id string) []string {
	changed := []string{}
	for _, id := range questID() {
		quest := world.Quests[id]
		progress := c.quest[id]
		if progress == nil || progress.status != "active" {
			continue
		}
		if quest.Type == "kill" && quest.Target_id == npc_id && progress.kills < quest.Count {
			progress.kills++
			changed = append(changed, id)
		}
	}
	return changed
}

// termine quete
func completeQuest(c *Client, quest_id string) {
	c.quest[quest_id].status = "completed"
	c.quest[quest_id].finished = time.Now().Unix()
	c.credits += world.Quests[quest_id].Credits
}

func isRepeatable(c *Client, quest_id string) bool {
	q := world.Quests[quest_id]
	progress := c.quest[quest_id]
	if !q.Repeatable || progress == nil || progress.status != "completed" {
		return false
	}
	return time.Now().Unix()-progress.finished >= int64(q.Cooldown*60)
}

// mutex deja verouille
func deliverItem(c *Client, npc_id string, res *QuestReplyFormat) bool {
	for _, id := range questID() {
		q := world.Quests[id]
		prog := c.quest[id]
		if q.Type != "deliver" || q.Deliver_to != npc_id || prog == nil || prog.status != "active" {
			continue
		}
		if !gotItemLocked(c, q.Target_id) {
			continue
		}
		c.inventory = removeFromList(c.inventory, q.Target_id)
		completeQuest(c, id)
		res.Quest_ID = id
		res.Description = q.Description
		res.Reward = fmt.Sprintf("%d credits", q.Credits)
		res.Status = "completed"
		res.Progress = questsProgress(c, id)
		return true
	}
	return false
}

// joueur demande quete a un NPC de la salle
func questAsk(c *Client, txt string) (QuestReplyFormat, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	res := QuestReplyFormat{}
	npc_id := findNPC(npcInRoomLocked(c.room), txt)
	if npc_id == "" {
		return res, protocol.ErrNpcNotFound
	}
	if deliverItem(c, npc_id, &res) {
		return res, ""
	}
	quest_id := ""
	cooldown := false
	for _, id := range questID() {
		if world.Quests[id].Giver != npc_id {
			continue
		}
		prog := c.quest[id]
		if isRepeatable(c, id) {
			c.quest[id] = nil // on recommence la quete a zero
			prog = nil
		}
		if prog == nil || prog.status != "completed" {
			quest_id = id
			break
		}
		if world.Quests[id].Repeatable {
			cooldown = true
		}
	}
	if quest_id == "" && cooldown {
		return res, protocol.ErrQuestCooldown
	}
	if quest_id == "" {
		return res, protocol.ErrNoQuest
	}
	q := world.Quests[quest_id]
	res.Quest_ID = quest_id
	res.Description = q.Description
	res.Reward = fmt.Sprintf("%d credits", q.Credits)

	if c.quest[quest_id] == nil {
		c.quest[quest_id] = &QuestPorgress{status: "active"}
		if q.Type == "deliver" {
			c.inventory = append(c.inventory, q.Target_id)
		}
		res.Status = "active"
		res.Progress = questsProgress(c, quest_id)
		return res, ""
	}
	finished := false
	if q.Type == "fetch" && gotItemLocked(c, q.Target_id) {
		c.inventory = removeFromList(c.inventory, q.Target_id)
		spawn := itemSpawn(q.Target_id)
		if spawn == "" {
			spawn = c.room
		}
		roomItems[spawn] = append(roomItems[spawn], q.Target_id)
		finished = true
	}
	if q.Type == "kill" && c.quest[quest_id].kills >= q.Count {
		finished = true
	}
	if q.Type == "deliver" && !gotItemLocked(c, q.Target_id) {
		c.inventory = append(c.inventory, q.Target_id)
	}
	if finished {
		completeQuest(c, quest_id)
	}
	res.Status = c.quest[quest_id].status
	res.Progress = questsProgress(c, quest_id)
	return res, ""
}

// QUEST <npc>
func questNPC(c *Client, args string) {
	txt := cleanName(args)
	if txt == "" {
		replyCmd(c, protocol.ErrBadRequest)
		return
	}
	res, err := questAsk(c, txt)
	if err != "" {
		replyCmd(c, err)
		return
	}
	replyJSON(c, res)
	evt := "quest_accepted"
	if res.Status == "completed" {
		evt = "quest_completed"
	}
	logEvent("INFO", evt, map[string]string{"player": c.name, "quest": res.Quest_ID, "progress": res.Progress})
}

// QUESTS -> OK [{...}]
func questsCMD(c *Client) {
	stateMutex.Lock()
	list := []QuestLineReply{}
	for _, id := range questID() {
		progress := c.quest[id]
		if progress != nil {
			list = append(list, QuestLineReply{Quest_id: id, Status: progress.status, Progress: questsProgress(c, id)})
		}
	}
	stateMutex.Unlock()
	replyJSON(c, list)
}
