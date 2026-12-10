*This activity has been created as part of the 42 curriculum by siyliu, maflamen.*

# TAP - The Answer Protocol

## Description
TAP is a small multiplayer text adventure (a MUD) written in Go. A TCP server hosts a shared world, **Neo-Commons, 2150**: a city run by an AI, the Arbiter, where players explore rooms, talk to NPCs, pick up items, take quests, form groups and chat in real time.

The attached **RFC** provides basic command structures but deliberately leaves implementation details unspecified, requiring our group to make design decisions.

Our program structure:
- `cli_client/` : a terminal client
- `gui_client/` : a graphical client (Fyne here)
- `server/` : game server(TCP, one goroutine per player)
- `tools/` : constants and standard/personalized error codes
- `yamls/` : the world data

## Instructions

Required: Go 1.26+, Fyne for graphical interface(`make deps` for installing it)

Commands:
```sh
make install        # download Go modules
make run-server     # start server on default port 4242
make run-client     # start CLI client
make run-client-gui # start GUI client
make lint           # check format
make clean          #
```

## Resources
https://go.dev/learn/
https://pkg.go.dev/net
https://www.nicelydev.com/golang/struct-go
https://mohitkhare.com/blog/go-makefile/
https://www.stephane-robert.info/docs/developper/programmation/golang/methodes/
https://docs.fyne.io/started/windows/
https://go.dev/blog/using-go-modules

Usage of AI:
Description of the project and how every parts work

## Additional sections

### Architecture
The CLI_client and GUI_client are conneted to server via port 4242, speaking a simple, line-based TCP protocol.
There is one goroutine per player (`handlePlayer`) which shares the game state, protected by stateMutex.

**Server (`server/`)**
- `main.go`: load and check world info, then `net.Listen` on the port. `acceptLoop` waits for players with `Accept` and starts `go handlePlayer` for each one, so many players can play at the same time.
- `client.go`: life of one connnection. A `bufio.Scanner` rebuilds lines for TCP steam (so commands split over several packets or several commands in one packet). Lines can't be longer than 1024 bytes.
- `combat.go`, `quest.go`, `group.go`, `items.go`, `quest.go`: game utils
- `log.go`: JSON format logs
- `commands.go`: `readLine` splits a line into command and call right function (`CONNECT`, `LOOK`, `MOVE`, `CHAT`, `WHO`..)
- `world.go`: world structure and parser

**Shared** players, items, npcs, groups, quests are protected by a `StateMutex`. A command locks, changes the state, unlocks it. So two players can never pick up the same item for example.
- The list of players to notify is built at the same time as the change, under mutex, so a player who moves at that moment never receives an event that does not concern them.
- On disconnection (`QUIT`) the server removes the player from their room and group, drops their items in the room, frees the name and tells other players.

**Client
- Clients keep the list of cmds they sent, in order. The server answers each command one `OK`/`ERR` line, in the same order, so each answer is matched with its command. `EVT` lines can arrive at any moment (and never touch that list)
- CLI: one goroutine reads keyboard, another reads server and prints each line as soon as it arrives, so events appear while the user types.
- GUI: During the first connection, one goroutine dials the server; if an error happens, an error message will be logged and the connect button will be re-enabled. Once the connection is established, a listen goroutine will continuously run in the background to receive the messages from the server and call the corresponding handler function for each command. Apart from these two goroutines, a UI thread is run for visual functionalities.

### Protocol Implementation
The server follows **RFC42TAP**: 
- TCP
- UTF-8
- One message per line ending with `\n`
- Greeting `OK hello proto=1`
- Answers `OK`/`ERR`
- Events `EVT`
- Errors codes

All specified commands, events are implemented and we added personalized commands:
- `DEFEND`
- `FLEE`
- `USE`
- `GROUP MEMBERS`

**Deviations**
- Name : 1 to 10 letters or digits, unique (case-insensitive)
- Items : can be spelled by ID(item.parcel), ID without prefix(parcel), display name (Parcel), (case-insensitive)
- Chat : control characters removed from messages. Sender also receives `EVT..CHAT` line
- Group : Only leader can invite. You need an invitation to join a group. If leader leaves group, oldest member replace him
- Items if disconnect: Items are dropped in player's last room
- Attack: RFC fields + counter_dmg
- Status : RFC fields + credits
- Errors: Personalized errors (`tools/protocol.go`)
- User_friend cmds : Personalized/game related commands (`cli_client/user_friendly.go`) (write `help` to see them)

### Combat System
- One command per turn: `ATTACK npc` the player hits first, then enemy hits back if still alive
- Damage `attack + random(0 - 3) - defense. Player attack is 10 + attack bonus among items carried
    Enemy stats (hp, attack, defense) in world file.
- Defend: next hit does half damage
- Flee: 1 chance in 2 to escape through random exit
- Use item: items with heal restore health
- Boost item: `USE augment chip` gives +5 attack (`boost` in world file) until the player dies (bonus reset at respawn). `STATUS` shows current attack
- Item respawn: a used item with `respawn: N` in world file comes back in its starting room after N seconds (augment chip and ration pack: 5 s)
- Status: health, state(healthy, injured, combat) and credits
- Death: at 0 HP player respawns in start room with 30 HP and keeps their items
- Enemies can be fought by several players. A dead enemy respawn after its `respawn` time.
- Every turn logged and sent to other players in room as `EVT ROOM FIGHT player npc damage=...`

### Quest System

- `Quest (npc)` accepts first quest of the npc with `status: active`
- Three types of quest : `fetch`: bring an item(target_id) to the npc, `kill`: defeat an enemy(target_id), `deliver`: the giver hands you an item(target_id) and you bring it to another npc(deliver_to)
- Kills are counted when player defeats enmy. a fetch quest is done while player carries item
- To complete the quest, player goes back to npc and types `QUEST (npc)` again. If quest completed, you receive credits, otherwise current progress is shown.
- A fetched item goes back to its place after quest completed
- For a `deliver` quest, player types `QUEST (npc)` in front of the receiver (deliver_to): the item leaves the inventory and the quest is completed. If the item was lost, asking the giver again gives a new one.
- Quests with `repeatable: true` can be done again once `cooldown_minutes` have passed since completion (progress restarts at zero). Before that, the giver answers `ERR 417 QUEST_COOLDOWN`.
- `QUESTS` lists players quests with their status and progress
- Quest not saved  after player disconnects

### World Design
The world description is in `yamls/world.yaml` and is checked when server starts. When server starts check if start room exists, every exit leads to room, items and npc exists and placed....
An invalid world stops server with clear error msg.

```
Assembly ── Arbiter Hub ── High-end Club
    │            │
  Plaza ───── Job Center
    │            │
   Bar  ─────  Commons Hall
    │
  Black Market
```

- 8 rooms with a loop (plaza - job_center - common_hall - bar). Game starts in Arbiter Hub
- NPC role enemies (police officer, elite delegate), quest givers (work delegate, law maker, job clerk) and just talking npcs (arbiter, bartender, black market dealer)
- Items : Parliamentary pass, Ration pack, Augment Chip, Forged ID, Parcel
- Quests : *Defend the protest* (defeat the police), *Find a supporter* (defeat elite delegate), *Delivery shift* (the job clerk gives a parcel, deliver it to the bartender).


### Server Logging

- Every log line is a JSON object written to standard output, with level (`level: INFO/WARN/ERROR`), timestamp (`ts`) and event (`event`):

  ```json
  {"event":"command","ip":"[::1]:40640","player":"maflamen","cmd":"LOOK","args":"","level":"INFO","ts":"2026-12-04 12:51:41"}
  ```
- Logged events: server start and world loading, connections and disconnections (IP), every cmd, every answer, every event sent, items moves...
- A mutex keeps two goroutines from writing the same line at the same time
- To save or  filtr log: `./server_bin > serve.log`.
- Abuse detction (`WARN` logs, error `ERR 429 TOO_MANY_REQUESTS`):
  - Command flooding: a client may send at most 10 commands per second (`MAX_CMD_PER_SECOND`, `server/client.go`). Extra commands are refused with `ERR 429 TOO_MANY_REQUESTS` and logged once as `command_flood`; the client stays connected.
  - Rapid connections: one IP may open at most 5 connections in 10 seconds (`MAX_CONNECTIONS`, `CONNECTION_WINDOW`, `server/main.go`). Extra connections receive `ERR 429 TOO_MANY_REQUESTS`, are closed and logged as `rapid_connections`.

  ```json
  {"event":"command_flood","ip":"127.0.0.1:59910","level":"WARN","player":"Bob","ts":"2026-12-08 18:49:24"}
  {"event":"rapid_connections","ip":"127.0.0.1","level":"WARN","ts":"2026-12-08 18:49:26"}
  ```

### Group Contributions

siyliu : GUI_CLIENT, Makefile, world_design, yaml
maflamen: CLI_CLIENT, SERVER, Makefile, protocol, README

### Building and Running

```sh
make install        # Download Go modules
make deps           # Download x11 librairies Fyne needs
make build          # Build server_bin, cli_bin, gui
make run-server     # Build and start server
make run-client     # Build and start CLI client
make run-client-gui # Build and start GUI client (with -host / -port)
make fmt            # Format code with gofmt
make lint           # Check format and run
make clean          # Remove binaries
```
variables can be changed on command line (PORT, HOST, WORLD)

### Testing

- Manual sessions with `nc localhost 4242` typing raw RFC commands
- Several clients at the same time to check presence events, chats, player count
- Abrupt disconnection (e.g. ctrl+c) : check if other players receive `PRESENCE LEAVE` and `STATS` and server keeps running
- Abuse detection: paste more than 10 commands at once (`ERR 429` + `command_flood` log), open more than 5 `nc` connections within 10 seconds (`rapid_connections` log)
(printf 'CONNECT Bob\n'; for i in $(seq 15); do printf 'WHO\n'; done; sleep 1) | nc localhost 4242
for i in 1 2 3 4 5 6 7; do nc -w 1 localhost 4242 </dev/null; done
- Invalid world files