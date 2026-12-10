package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type lookData struct {
	Room struct {
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Exit        map[string]string `json:"exits"`
	} `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

type whoData struct {
	Room   []string `json:"room"`
	Server int      `json:"server"`
}

type talkData struct {
	NPC      string `json:"npc"`
	Dialogue string `json:"dialogue"`
}

type useData struct {
	HP     int    `json:"hp"`
	Used   string `json:"used"`
	Attack int    `json:"attack"`
}

type attackData struct {
	Attacker_HP int    `json:"attacker_hp"`
	Target_HP   int    `json:"target_hp"`
	Dmg         int    `json:"damage"`
	CounterDmg  int    `json:"counter_damage"`
	Status      string `json:"status"`
}

type statusData struct {
	HP      int    `json:"hp"`
	Max_HP  int    `json:"max_hp"`
	Status  string `json:"status"`
	Credits int    `json:"credits"`
	Attack  int    `json:"attack"`
}

type fleeData struct {
	HP         int    `json:"hp"`
	CounterDmg int    `json:"counter_damage"`
	Status     string `json:"status"`
	Room       string `json:"room"`
}

type questData struct {
	Quest_ID    string `json:"quest_id"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
	Progress    string `json:"progress"`
}

type membersData struct {
	Group   string   `json:"group"`
	Leader  string   `json:"leader"`
	Members []string `json:"members"`
}

func listOr(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	return strings.Join(list, ", ")
}

func formatLook(data string) string {
	var look lookData
	if json.Unmarshal([]byte(data), &look) != nil {
		return data
	}
	exits := []string{}
	for direction := range look.Room.Exit {
		exits = append(exits, direction)
	}
	sort.Strings(exits)

	txt := "== " + look.Room.Name + " ==\n"
	txt += look.Room.Description + "\n"
	txt += "Exits:	" + listOr(exits) + "\n"
	txt += "Players: " + listOr(look.Players) + "\n"
	txt += "Items: " + listOr(look.Items) + "\n"
	txt += "NPCs: " + listOr(look.NPCs)

	return txt
}

func formatWho(data string) string {
	if strings.HasPrefix(data, "players=") {
		return "Players online: " + strings.TrimPrefix(data, "players=")
	}
	var who whoData
	if json.Unmarshal([]byte(data), &who) != nil {
		return data
	}
	return fmt.Sprintf("Here: %s\nPlayers online: %d", listOr(who.Room), who.Server)
}

// remove item prefix (item.) and item underscore
func removeUnderscore(item_id string) string {
	name := strings.TrimPrefix(item_id, "item.")
	return strings.ReplaceAll(name, "_", " ")
}

func formatInventory(data string) string {
	var items []string
	if json.Unmarshal([]byte(data), &items) != nil {
		return data
	}
	if len(items) == 0 {
		return "INVENTORY EMPTY"
	}
	line := fmt.Sprintf("[INVENTORY (%d)]", len(items))
	for _, id := range items {
		line += "\n  - " + removeUnderscore(id)
	}
	return line
}

func formatTalk(data string) string {
	var talk talkData
	if json.Unmarshal([]byte(data), &talk) != nil {
		return data
	}
	return talk.NPC + ": " + talk.Dialogue
}

func formatUse(data string) string {
	var use useData
	if json.Unmarshal([]byte(data), &use) != nil {
		return data
	}
	return fmt.Sprintf("You use %s [HP: %d | ATTACK: %d]", use.Used, use.HP, use.Attack)
}

func formatAttack(data string) string {
	var attack attackData
	if json.Unmarshal([]byte(data), &attack) != nil {
		return data
	}
	line := fmt.Sprintf("Hit: %d dmg [Enemy: %d HP]", attack.Dmg, attack.Target_HP)
	switch attack.Status {
	case "victory":
		line += " Victory ! WOW !"
	case "defeated":
		line += fmt.Sprintf("Counter hit: %d dmg. You die and respawn at start room ;;", attack.CounterDmg)
	default:
		line += fmt.Sprintf(" || Counter hit: %d dmg. [Your HP: %d]", attack.CounterDmg, attack.Attacker_HP)
	}
	return line
}

func formatStatus(data string) string {
	var status statusData
	if json.Unmarshal([]byte(data), &status) != nil {
		return data
	}
	return fmt.Sprintf("HP: %d/%d | Attack: %d | [%s] | Credits: %d", status.HP, status.Max_HP, status.Attack, status.Status, status.Credits)
}

func formatFlee(data string) string {
	var flee fleeData
	if json.Unmarshal([]byte(data), &flee) != nil {
		return data
	}
	switch flee.Status {
	case "defeated":
		return fmt.Sprintf("Fail to escape and take %d dmg. You died ! Respawn in start room", flee.CounterDmg)
	case "fled":
		return "You run away to " + flee.Room
	}
	return fmt.Sprintf("Fail to escape and take %d dmg [Your HP: %d]", flee.CounterDmg, flee.HP)
}

func formatQuest(data string) string {
	var quest questData
	if json.Unmarshal([]byte(data), &quest) != nil {
		return data
	}
	if quest.Status == "completed" {
		return "Quest completed: " + quest.Quest_ID + " | Reward: " + quest.Reward
	}
	return "Quest " + quest.Quest_ID + "[" + quest.Progress + "] " + quest.Description + " | Reward: " + quest.Reward
}

func formatQuests(data string) string {
	var quests []questData
	if json.Unmarshal([]byte(data), &quests) != nil {
		return data
	}
	if len(quests) == 0 {
		return "You have no quest"
	}
	line := "Quests:"
	for _, q := range quests {
		line += "\n " + q.Quest_ID + ": " + q.Status + "[" + q.Progress + "]"
	}
	return line
}

func formatGroup(data string) string {
	if !strings.HasPrefix(data, "{") {
		return "Your're in group " + strings.TrimPrefix(data, "group=")
	}
	var mem membersData
	if json.Unmarshal([]byte(data), &mem) != nil {
		return data
	}
	return fmt.Sprintf("Group %s	| Leader: %s	| Members: %s ", mem.Group, mem.Leader, strings.Join(mem.Members, ", "))
}
