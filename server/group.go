package main

import (
	"fmt"
	"strings"
	protocol "tap/tools"
)

type Group struct {
	ID      string
	Members []*Client
	Leader  *Client
	Invited map[*Client]bool
}

type membersReply struct {
	Group   string   `json:"group"`
	Leader  string   `json:"leader"`
	Members []string `json:"members"`
}

var groups = map[string]*Group{}
var groupID = 0

func findPlayer(name string) *Client {
	for c := range clients {
		if c.name != "" && strings.EqualFold(c.name, name) {
			return c
		}
	}
	return nil
}

// cree groupe avec leader en chef
func createGroup(leader *Client) (string, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if leader.group != nil {
		return "", protocol.ErrAlreadyInGroup
	}
	groupID++
	g := &Group{
		ID:      fmt.Sprintf("grp.%d", groupID),
		Members: []*Client{leader},
		Leader:  leader,
		Invited: map[*Client]bool{},
	}
	groups[g.ID] = g
	leader.group = g
	return g.ID, ""
}

// invite plyaer dans groupe de c
func invitePlayer(c *Client, player string) (*Client, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if c.group == nil {
		return nil, protocol.ErrNotInGroup
	}
	if c.group.Leader != c {
		return nil, protocol.ErrNotLeader
	}
	target := findPlayer(player)
	if target == nil {
		return nil, protocol.ErrPlayerNotFound
	}
	if target.group != nil {
		return nil, protocol.ErrAlreadyInGroup
	}
	c.group.Invited[target] = true
	return target, ""
}

// fait entrer c dand group de leader. Faut avoir ete invite
func joinGroup(c *Client, leader string) (string, []*Client, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if c.group != nil {
		return "", nil, protocol.ErrAlreadyInGroup
	}
	l := findPlayer(leader)
	if l == nil || l.group == nil || l.group.Leader != l {
		return "", nil, protocol.ErrPlayerNotFound
	}
	gr := l.group
	if !gr.Invited[c] {
		return "", nil, protocol.ErrNotInvited
	}
	delete(gr.Invited, c)
	o := append([]*Client{}, gr.Members...)
	gr.Members = append(gr.Members, c)
	c.group = gr
	return gr.ID, o, ""
}

// fait sortir c du groupe. Si chef, plus ancien group devient chef. Si vide, supprime. Rnevoie membres restants
func leaveGroup(c *Client) ([]*Client, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	g := c.group
	if g == nil {
		return nil, protocol.ErrNotInGroup
	}
	g.Members = listPlayersWithout(g.Members, c)
	c.group = nil
	if len(g.Members) == 0 {
		delete(groups, g.ID)
		return []*Client{}, ""
	}
	if g.Leader == c {
		g.Leader = g.Members[0]
	}
	m := append([]*Client{}, g.Members...)
	return m, ""
}

// renvoie le groupe de c avec son chef et ses membres
func groupMembers(c *Client) (membersReply, string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	var res membersReply
	if c.group == nil {
		return res, protocol.ErrNotInGroup
	}
	res.Group = c.group.ID
	res.Leader = c.group.Leader.name
	res.Members = []string{}
	for _, m := range c.group.Members {
		res.Members = append(res.Members, m.name)
	}
	return res, ""
}

func memberGroup(c *Client) []*Client {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	if c.group == nil {
		return nil
	}
	m := append([]*Client{}, c.group.Members...)
	return m
}

// GROUP CREATE | GROUP INVITE <name> | GROUP JOIN <name> | GROUP LEAVE | GROUP MEMBERS
func groupCMD(c *Client, args string) {
	action, player, _ := strings.Cut(args, " ")
	action = strings.ToUpper(action)
	player = strings.TrimSpace(player)

	switch action {
	case "CREATE":
		id, err := createGroup(c)
		if err != "" {
			replyCmd(c, err)
			return
		}
		replyCmd(c, "OK group="+id)
		logEvent("INFO", "group_created", map[string]string{"player": c.name, "group": id})

	case "INVITE":
		if player == "" {
			replyCmd(c, protocol.ErrBadRequest)
			return
		}
		target, err := invitePlayer(c, player)
		if err != "" {
			replyCmd(c, err)
			return
		}
		replyCmd(c, "OK")
		logEvent("INFO", "group_invite", map[string]string{"player": c.name, "invited": target.name})
		sendToAll([]*Client{target}, "EVT GROUP INVITE "+c.name)

	case "JOIN":
		if player == "" {
			replyCmd(c, protocol.ErrBadRequest)
			return
		}
		id, o, err := joinGroup(c, player)
		if err != "" {
			replyCmd(c, err)
			return
		}
		replyCmd(c, "OK group="+id)
		logEvent("INFO", "group_joined", map[string]string{"player": c.name, "group": id})
		sendToAll(o, "EVT GROUP JOIN "+c.name)

	case "LEAVE":
		o, err := leaveGroup(c)
		if err != "" {
			replyCmd(c, err)
			return
		}
		replyCmd(c, "OK")
		logEvent("INFO", "group_left", map[string]string{"player": c.name})
		sendToAll(o, "EVT GROUP LEAVE "+c.name)

	case "MEMBERS":
		res, err := groupMembers(c)
		if err != "" {
			replyCmd(c, err)
			return
		}
		replyJSON(c, res)

	default:
		replyCmd(c, protocol.ErrBadRequest)
	}
}
