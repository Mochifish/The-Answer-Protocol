package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// pour que 2 goroutines n'ecrivent pas logs en mm temps
var logMutex sync.Mutex

// ecrit une ligne de log en format JSON
// level = INFO/WARN/ERROR
func logEvent(level string, event string, fields map[string]string) {
	format := map[string]string{
		"ts":    time.Now().Format(time.DateTime),
		"level": level,
		"event": event,
	}
	for key, value := range fields {
		format[key] = value
	}
	data, err := json.Marshal(format)
	if err != nil {
		return
	}
	logMutex.Lock()
	fmt.Println(string(data))
	logMutex.Unlock()
}
