package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

type World struct {
	Start  string
	Rooms  map[string]*Room
	Items  map[string]*Item
	NPCs   map[string]*NPC
	Quests map[string]*Quest
}

type Room struct {
	Id          string
	Name        string
	Description string
	Exits       map[string]string
	Items       []string
	Npcs        []string
}

type Item struct {
	Id          string
	Name        string
	Description string
	Attack      int
	Heal        int
	Boost       int
	Respawn     int
}

type Stats struct {
	HP      int
	Attack  int
	Defense int
	speed   int
}

type NPC struct {
	Id          string
	Name        string
	Description string
	Dialogue    []string
	Enemy       bool
	Stats       `yaml:"stats"`
	Respawn     int
}

type Quest struct {
	Giver       string `yaml:"quest_giver"`
	Description string
	Type        string
	Target_id   string
	Count       int
	Deliver_to  string `yaml:"deliver_to"`
	Repeatable  bool
	Cooldown    int `yaml:"cooldown_minutes"`
	Reward      `yaml:"reward"`
}

type Reward struct {
	Credits    int
	Reputation int
}

var world *World

// lit .yaml et verifie si correct
func loadWorld(path string) (*World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	w := &World{}
	err = yaml.Unmarshal(data, w)
	if err != nil {
		return nil, err
	}
	err = checkWorld(w)
	if err != nil {
		return nil, err
	}
	return w, nil
}

// verifie si monde coherent : sorties vers salles, NPC items bien places
func checkWorld(w *World) error {
	err := checkItems(w)
	if err != nil {
		return err
	}
	err = checkRooms(w)
	if err != nil {
		return err
	}
	err = checkNPCs(w)
	if err != nil {
		return err
	}
	return checkQuests(w)
}

func checkRooms(w *World) error {
	if len(w.Rooms) == 0 {
		return fmt.Errorf("World has no room")
	}
	if w.Rooms[w.Start] == nil {
		return fmt.Errorf("Start room %q doesnt exist", w.Start)
	}
	where := map[string]string{} //item ou NPC
	for id, room := range w.Rooms {
		if room == nil || room.Name == "" {
			return fmt.Errorf("Room %q has no name", id)
		}
		room.Id = id
		for direct, target := range room.Exits {
			if w.Rooms[target] == nil {
				return fmt.Errorf("Room %q exit %q goes to unknown room %q", id, direct, target)
			}
		}
		for _, item_id := range room.Items {
			if w.Items[item_id] == nil {
				return fmt.Errorf("room %q has unknown item %q", id, item_id)
			}
			if where[item_id] != "" {
				return fmt.Errorf("Item %q placed twice : %q and %q", item_id, where[item_id], id)
			}
			where[item_id] = id
		}
		for _, npc_id := range room.Npcs {
			if w.NPCs[npc_id] == nil {
				return fmt.Errorf("Room %q has unknown npc %q", id, npc_id)
			}
			if where[npc_id] != "" {
				return fmt.Errorf("NPC %q placed twice : %q and %q", npc_id, where[npc_id], id)
			}
			where[npc_id] = id
		}
	}
	return nil
}

func checkItems(w *World) error {
	for id, item := range w.Items {
		if item == nil || item.Name == "" {
			return fmt.Errorf("Item %q has no name", id)
		}
		if item.Heal < 0 || item.Attack < 0 {
			return fmt.Errorf("Heal and Attack cant be negative !")
		}
		item.Id = id
	}
	return nil
}

func checkNPCs(w *World) error {
	for id, npc := range w.NPCs {
		if npc == nil || npc.Name == "" {
			return fmt.Errorf("NPC %q has no name", id)
		}
		if npc.HP < 0 || npc.Attack < 0 || npc.Defense < 0 || npc.Respawn < 0 {
			return fmt.Errorf("NPC %q HP, attack, defense, resapwn must be psoitive", id)
		}
		if npc.Enemy && npc.HP == 0 {
			return fmt.Errorf("Enemy %q HP must be > 0", id)
		}
		npc.Id = id
	}
	return nil
}

func checkQuests(w *World) error {
	for id, quest := range w.Quests {
		if quest == nil || quest.Description == "" {
			return fmt.Errorf("Quest %q has no description", id)
		}
		if w.NPCs[quest.Giver] == nil {
			return fmt.Errorf("Dont know who gave quest %q", id)
		}
		if quest.Type == "fetch" {
			if w.Items[quest.Target_id] == nil {
				return fmt.Errorf("Quest %q has unknow item %q", id, quest.Target_id)
			}
			quest.Count = 1
		}
		if quest.Type == "kill" {
			npc := w.NPCs[quest.Target_id]
			if npc == nil || !npc.Enemy {
				return fmt.Errorf("Quest %q: %q is not an enemy ", id, quest.Target_id)
			}
			if quest.Count < 1 {
				return fmt.Errorf("quest %q: count must be at least 1", id)
			}
		}
		if quest.Type == "deliver" {
			if w.Items[quest.Target_id] == nil {
				return fmt.Errorf("Quest %q has unknow item %q", id, quest.Target_id)
			}
			if w.NPCs[quest.Deliver_to] == nil {
				return fmt.Errorf("Quest %q: unknown npc to deliver %q", id, quest.Deliver_to)
			}
			quest.Count = 1
		}
		if quest.Cooldown < 0 {
			return fmt.Errorf("Quest %q: cooldown_minutes cant be negative", id)
		}
		if quest.Type != "fetch" && quest.Type != "kill" && quest.Type != "deliver" {
			return fmt.Errorf("Quest %q has unknown type %q (fetch, kill or deliver)", id, quest.Type)
		}
	}
	return nil
}
