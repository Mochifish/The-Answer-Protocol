# Neo-Commons, 2150: Game Design

> Content of the world: rooms, NPCs, items, quests, events, chat, commands

---
## 1. Rooms

| Room | Utility | Inside |
|---|---|---|
| **Assembly** | Voting on laws. Needs a Parliamentary Pass. | Law Maker, live vote count |
| **Central Plaza** | The hub: debate, protests, finding supporters. | Elite delegate, Worker delegate, Police patrols, protest events |
| **Bar** | Rumors and cheap supplies. | Bartender |
| **High-end Club** | Elite-only. Needs a Forged ID if you are not Elite. | 
| **Commons Hall** | Safe zone. No combat. | respawn point, group meeting place |
| **Arbiter Hub** | Information. Shows the meters, today's law and its predicted effects. No combat. | Arbiter (`TALK arbiter`) |
| **Black Market** | Illegal goods and risk. | Dealer (Forged ID, Augment Chip), Police may raid |
| **Job Center** | Main place to earn credits (small quests). | Job Clerk |

---
## 2. Map

```
Assembly ── Arbiter Hub ── High-end Club
    │            │
  Plaza ───── Job Center
    │            │
   Bar  ─────  Commons Hall
    │
  Black Market
```
---

## 3. NPCs

| NPC | Role | Location
|---|---|---|
| **Police** | Enemy for combat. Patrols the Black Market and protests. | Plaza, Black Market |
| **Law Maker** | Dialogue and quest-giver. Runs the voting. | Assembly |
| **Black Market Dealer** | Sells restricted items. | Black Market |
| **The Arbiter** | Registers each player in a faction based on their answers at the start. Gives info on world stats. | Arbiter Hub |
| **Bartender** | Involved in job center delivery quest | Bar |
| **Elite Delegate** | Enemy NPC. Fought by Workers and Drifters. | Plaza |
| **Worker Delegate** | Enemy NPC. Fought by Elites and Drifters. | Plaza |
| **Job Clerk** | Give job quests for credits | Job Center |

---

## 4. Items

| Item | Use | How to get
|---|---|---|
| **Parliamentary Pass** | Needed to enter the Assembly | Can be found in the plaza |
| **Ration Pack** | Healing. | Can be found in the Commons Hall |
| **Augment Chip** | Boosts combat stats. | Can be purchased from black market dealer |
| **Forged ID** | Bypasses the Club's class lock. | Can be purchased from black market dealer |
| **Parcel** | Item for the delivery shift quest | Job center. Once delivered to the bartender, it will return to the job center |

## 5. Chat

| Channel | Use |
|---|---|
| `CHAT GLOBAL` | Public debate |
| `CHAT ROOM` | Local talk |
| `CHAT GROUP` | Faction or party strategy |

---

## 6. Events
**Events defined by TAP**: room presence, chat (room, global, group), group invite/join/leave, and player count.

**Events need to be defined and documented**: Vote results, combat rounds, faction wins and meter changes.

| Event | Description | Trigger | Duration |
|---|---|---|---|
| **Law voting** | The Assembly opens, players vote through the Law Maker, the result is broadcast and meters update. | Every 10 minutes | 2 min
| **Protest** | The Plaza fills up, and the server broadcasts an event when enough players gather. Police may spawn and trigger combat. | Fairness <= 40 or Well-being <= 40, checked every 10 min, at most once per 30 min | 3 min
| **Arbiter review** | A periodic vote to keep or replace a law. | Every 30 min | 2 min

---

## 7. Commands

| Command | Use |
|---|---|
| `TALK law_maker` | Propose or vote |
| `QUEST` `COMPLETE_QUEST` `ABANDON_QUEST`| Request a quest and quest tracking |
| `USE_ITEM` | Use items |
| `CHAT` | Channels for debate |
| `GROUP` | Factions |
| `ATTACK` + `DEFEND` / `FLEE` | Combat |
