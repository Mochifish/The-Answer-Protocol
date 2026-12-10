package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"tap/tools"

	"fyne.io/fyne/v2"
)

func connectGUI(c *client) error {
	addr := net.JoinHostPort("localhost", strconv.Itoa(protocol.PORT))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	c.conn = conn
	return nil
}

func (c *client) send(cmd string, onReply func(reply string)) error {
	c.pendingMutex.Lock()
	defer c.pendingMutex.Unlock()
	_, err := fmt.Fprintf(c.conn, "%s\n", cmd)
	if err != nil {
		return err
	}
	c.pending = append(c.pending, pendingCmd{cmd, onReply})
	return nil
}

func (c *client) listen(onEvent func(line string), onClose func()) {
	server := bufio.NewScanner(c.conn)
	for server.Scan() {
		line := server.Text()

		if strings.HasPrefix(line, "EVT") {
			fyne.Do(func() {
				onEvent(line)
			})
			continue
		}

		c.pendingMutex.Lock()
		if len(c.pending) == 0 {
			c.pendingMutex.Unlock()
			continue
		}
		p_cmd := c.pending[0]
		c.pending = c.pending[1:]
		c.pendingMutex.Unlock()

		fyne.Do(func() {
			p_cmd.onReply(line)
		})
	}
	c.pendingMutex.Lock()
	c.conn.Close()
	c.conn = nil
	c.pending = nil
	c.pendingMutex.Unlock()
	fyne.Do(onClose)
}

func (c *client) connected() bool {
	c.pendingMutex.Lock()
	defer c.pendingMutex.Unlock()
	return c.conn != nil
}
