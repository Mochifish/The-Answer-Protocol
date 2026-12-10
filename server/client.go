package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"tap/tools"
	"time"
)

type Client struct {
	ip        string
	connect   net.Conn
	name      string
	room      string
	inventory []string
	hp        int
	group     *Group
	combat    string
	defend    bool
	credits   int
	quest     map[string]*QuestPorgress
	sec       int64
	nbCmd     int
	bonus_att int
}

var clients = map[*Client]bool{}
var stateMutex sync.Mutex

const MAX_CMD_PER_SEC = 10

// add client and return list length
func addClient(c *Client) int {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	clients[c] = true
	return len(clients)
}

// remove a client and return client list length
func removeClient(c *Client) int {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	delete(clients, c)
	return len(clients)
}

func setName(name string, c *Client) bool {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	for new := range clients {
		if strings.EqualFold(new.name, name) {
			return false
		}
	}
	c.name = name
	c.room = world.Start
	c.hp = MAX_HP
	c.quest = map[string]*QuestPorgress{}
	return true
}

// bouge player dans nouvelle salle. Note qui est present dans ancienne et nouvelle salle
func moveTo(c *Client, room string) ([]*Client, []*Client) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	old_room := c.room
	c.room = room
	c.combat = ""
	c.defend = false
	old_players := []*Client{}
	new_players := []*Client{}
	for o := range clients {
		if o.name == "" || o == c {
			continue
		}
		if o.room == old_room {
			old_players = append(old_players, o)
		}
		if o.room == room {
			new_players = append(new_players, o)
		}
	}
	return old_players, new_players
}

// renvoie liste de players dans la salle
func listPLayersInRoom(room string) []*Client {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	players := []*Client{}
	for c := range clients {
		if c.name != "" && c.room == room {
			players = append(players, c)
		}
	}
	return players
}

// liste joueurs qui CONNECT
func listPlayersConnected() []*Client {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	list := []*Client{}
	for c := range clients {
		if c.name != "" {
			list = append(list, c)
		}
	}
	return list
}

// liste joeurs sans joueur c
func listPlayersWithout(players []*Client, c *Client) []*Client {
	res := []*Client{}
	for _, o := range players {
		if o != c {
			res = append(res, o)
		}
	}
	return res
}

// envoie une ligne au client. Delai evite de bloquer serveur. Renvoie false si envoie echoue
func sendLine(line string, c *Client) bool {
	c.connect.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err := c.connect.Write([]byte(line + "\n"))
	return err == nil
}

// repond a cune commande et ecrit dans logs
func replyCmd(c *Client, line string) {
	level := "INFO"
	if strings.HasPrefix(line, "ERR") {
		level = "WARN"
	}
	logEvent(level, "response", map[string]string{"player": c.name, "ip": c.ip, "line": line})
	sendLine(line, c)
}

func sendToAll(players []*Client, line string) {
	logEvent("INFO", "event", map[string]string{"line": line, "recipients": fmt.Sprint(len(players))})
	for _, o := range players {
		sendLine(line, o)
	}
}

// previent tous les joeuurs du nb de joeur connectes
func eventStats() {
	list := listPlayersConnected()
	sendToAll(list, fmt.Sprintf("EVT STATS players=%d", len(list)))
}

// compte nb de command de c dans la seconde
func tooManyCmds(c *Client) bool {
	now := time.Now().Unix() //tps en sec
	if now != c.sec {
		c.sec = now
		c.nbCmd = 0
	}
	c.nbCmd++
	return c.nbCmd > MAX_CMD_PER_SEC
}

// deconnecte. retire joueur de la liste et previent autres joueurs
func disconnect(c *Client) {
	c.connect.Close()
	count := removeClient(c)
	logEvent("INFO", "client_disconnected", map[string]string{
		"ip":      c.ip,
		"player":  c.name,
		"clients": fmt.Sprint(count),
	})
	if c.name != "" {
		for _, id := range dropAllItems(c) {
			logEvent("INFO", "items_dropped", map[string]string{
				"player": c.name, "item": id, "room": c.room, "reason": "disconnected"})
		}
		o, err := leaveGroup(c)
		if err == "" {
			sendToAll(o, "EVT GROUP LEAVE "+c.name)
		}
		sendToAll(listPLayersInRoom(c.room), "EVT ROOM PRESENCE LEAVE "+c.name)
		eventStats()
	}
}

// s'occupe du client du debut a la fin de la connexion
func handlePlayer(conn net.Conn) {
	c := &Client{connect: conn, ip: conn.RemoteAddr().String()}
	count := addClient(c)
	logEvent("INFO", "client_connected", map[string]string{
		"ip":      c.ip,
		"clients": fmt.Sprint(count),
	})
	sendLine(protocol.INIT_GREETING, c)

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 256), protocol.MAX_LINE_BYTES+2)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if tooManyCmds(c) {
			sendLine(protocol.ErrTooManyRequests, c)
			if c.nbCmd == MAX_CMD_PER_SEC+1 {
				logEvent("WARN", "command_flood", map[string]string{"ip": c.ip, "player": c.name})
			}
			continue
		}
		if !readLine(c, line) {
			break
		}
	}
	if scanner.Err() == bufio.ErrTooLong {
		sendLine(protocol.ErrLineTooLong, c)
		logEvent("WARN", "line_too_long", map[string]string{"ip": c.ip})
	}
	disconnect(c)
}
