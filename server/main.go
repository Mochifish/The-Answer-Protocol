package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"tap/tools"
	"time"
)

// au plus MAX_CONNECTIONS connexions par IP sur CONNECTION_WINDOW secondes
const MAX_CONNECTIONS = 5
const CONNECTION_WINDOW = 10

// heures des dernieres connexions de chaque IP (utilise seulement par acceptLoop)
var lastConnections = map[string][]int64{}

// garde les connexions recentes de ip, ajoute la nouvelle. Renvoie true si trop
func tooManyConnections(ip string) bool {
	now := time.Now().Unix()
	recent := []int64{}
	for _, t := range lastConnections[ip] {
		if now-t < CONNECTION_WINDOW {
			recent = append(recent, t)
		}
	}
	recent = append(recent, now)
	lastConnections[ip] = recent
	return len(recent) > MAX_CONNECTIONS
}

// attend nouveaux client et lance goroutine pour chacun
func acceptLoop(l net.Listener) {
	for {
		conn, err := l.Accept()
		if err != nil {
			logEvent("WARN", "acceptation_failed", map[string]string{"error": err.Error()})
			continue
		}
		ip, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
		if tooManyConnections(ip) {
			logEvent("WARN", "rapid_connections", map[string]string{"ip": ip})
			conn.Write([]byte(protocol.ErrTooManyRequests + "\n"))
			conn.Close()
			continue
		}
		go handlePlayer(conn)
	}
}

func main() {
	port := flag.Int("port", protocol.PORT, "TCP port")
	path := flag.String("world", "yamls/world.yaml", "world file")
	flag.Parse()

	loaded, err := loadWorld(*path)
	if err != nil {
		logEvent("ERROR", "invalid_world", map[string]string{"file": *path, "error": err.Error()})
		os.Exit(1)
	}
	world = loaded
	initNPCs()
	initItems()
	logEvent("INFO", "world_loaded", map[string]string{
		"file":   *path,
		"rooms":  fmt.Sprint(len(world.Rooms)),
		"items":  fmt.Sprint(len(world.Items)),
		"npcs":   fmt.Sprint(len(world.NPCs)),
		"quests": fmt.Sprint(len(world.Quests)),
	})
	addr := fmt.Sprintf(":%d", *port)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		logEvent("ERROR", "listen_failed", map[string]string{"error": err.Error()})
		os.Exit(1)
	}
	defer l.Close()
	logEvent("INFO", "server_started", map[string]string{"port": fmt.Sprint(*port)})
	acceptLoop(l)
}
