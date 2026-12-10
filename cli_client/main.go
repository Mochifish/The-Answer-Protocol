package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	protocol "tap/tools"
)

var pending = []string{}
var pendingMutex sync.Mutex
var printMutex sync.Mutex //pour que goroutines n'ecrivent pas a l'ecran en mm temps

func main() {
	host := flag.String("host", "localhost", "server address")
	port := flag.Int("port", protocol.PORT, "server port")
	name := flag.String("name", "", "player name")
	flag.Parse()

	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println(protocol.ErrConnectionFailed, "-", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Println("Connected to", addr)
	go readServerLines(conn)

	if *name != "" {
		sendCmd(conn, "CONNECT "+*name)
	} else {
		fmt.Println("Start with : CONNECT <your name>")
	}
	readUser(conn)
}

func printMsg(txt string) {
	if txt == "" {
		return
	}
	printMutex.Lock()
	defer printMutex.Unlock()
	fmt.Print("\r" + txt + "\n> ")
}

func showPrompt() {
	printMutex.Lock()
	defer printMutex.Unlock()
	fmt.Print("> ")
}

func readUser(connect net.Conn) {
	user := bufio.NewScanner(os.Stdin)
	showPrompt()
	for user.Scan() {
		in := strings.TrimSpace(user.Text())
		if strings.ToLower(in) == "help" {
			printMsg(user_friendly)
			continue
		}
		line := translate(in)
		if line == "" {
			showPrompt()
			continue
		}
		sendCmd(connect, line)
	}
	sendCmd(connect, "QUIT")
	select {}
}

func sendCmd(conn net.Conn, line string) {
	cmd := strings.ToUpper(strings.Fields(line)[0])
	pendingMutex.Lock()
	pending = append(pending, cmd)
	pendingMutex.Unlock()

	_, err := conn.Write([]byte(line + "\n"))
	if err != nil {
		printMsg(protocol.ErrSendFailed + " - " + err.Error())
	}
}

func nextPending() string {
	pendingMutex.Lock()
	defer pendingMutex.Unlock()
	if len(pending) == 0 {
		return ""
	}
	cmd := pending[0]
	pending = pending[1:]
	return cmd
}

// lit lignes du serveur et affiche jusqu a la deconnexion
func readServerLines(conn net.Conn) {
	server := bufio.NewScanner(conn)
	for server.Scan() {
		line := server.Text()
		cmd := ""
		answer := strings.HasPrefix(line, "OK") || strings.HasPrefix(line, "ERR")
		if answer && line != protocol.INIT_GREETING {
			cmd = nextPending()
		}
		printMsg(formatLine(cmd, line))
	}
	printMutex.Lock()
	fmt.Println("\nConnection closed")
	printMutex.Unlock()
	os.Exit(0)
}
