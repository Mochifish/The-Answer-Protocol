# Combat

> Who can fight whom, player fight stats, fight flow, actions and formulas, death and respawn

## 1. Who can fight whom
- Police are enemies of Workers and Drifters only. If an Elite uses `ATTACK police`, the server refuses.

| Enemy | Worker | Drifter | Elite |
|---|---|---|---|
| Police Officer | Yes | Yes | **No** |
| Elite Delegate | Yes | Yes | No |
| Worker Delegate | No | Yes | Yes |

- No combat in `no_combat` rooms (Commons Hall, Arbiter Hub).
- No player vs player fights.
- **1v1 only:** an enemy already fighting someone is "busy", and you cannot attack it.

## 2. Stats

All players start with **100 HP**.

| | HP | Attack | defense | Speed | Flee chance |
|---|---|---|---|---|---|
| Elite | 100 | 7 | 2 | 1 | 40% |
| Worker | 100 | 7 | 1 | 2 | 50% |
| Drifter | 100 | 7 | 0 | 3 | 70% |
| Police Officer | 30 | 6 | 1 | 2 | |
| Elite Delegate | 30 | 6 | 2 | 1 | |
| Worker Delegate | 30 | 6 | 1 | 2 | |

Augment Chip: **+3 attack**.

Defeated enemies respawn after 1 minute.

## 3. Fight flow

1. `ATTACK <enemy>` starts the fight.
2. **Initiative:** the one with the higher Speed acts first. On a tie, the player acts first. It is decided once.
3. A round = one action by the first fighter, then one action by the second.
4. On the player's turn the server waits for a command: `ATTACK`, `DEFEND` or `FLEE`. The enemy always attacks.
5. The fight ends when someone reaches 0 HP, or the player flees or disconnects. In the last two cases, the enemy heals to full.

## 4. Actions and formulas

| Command | Effect |
|---|---|
| `ATTACK` | `damage = attack − target defense` (minimum 1) |
| `DEFEND` | Recover 5 HP |
| `FLEE` | Success chance = your flee chance. Success: move back to the room you came from, fight ends. Failure: the enemy hits you once |
| `STATUS` | Free. Shows your HP, the enemy HP, whose turn it is, and available actions |

**Example:** a Worker attacks a Police Officer. Worker damage = 7 − 1 = 6. Police damage = 6 − 1 = 5. The Police has 30 HP, so it dies after 5 hits. The Worker acts first (tie) and takes about 4 hits = 20 HP.

## 5. Rewards for defeating an NPC
| NPC | Credits | Vote bonus | Who can fight it |
|---|---|---|---|
| **Police Officer** | 3 | No | Worker, Drifter |
| **Elite Delegate** | 4 | Yes (1) | Worker, Drifter |
| **Worker Delegate** | 2 | Yes (1) | Elite, Drifter |

Rules:
- The reward is given **only to the winner**. If the player flees, dies or disconnects, nothing is given.
- Credits are given **every time**, but each NPC respawns only after 60 seconds.
- The vote bonus follows the delegate rules: maximum 1 stored per player. If one is already waiting, the player still gets the credits but no second bonus.
- These rewards are **in addition to quest rewards**. Examples: defeating 2 Police completes *Defend the Protest*, and the first delegate win completes *Find a Supporter*.
- The Elite Delegate pays more credits because it is the harder fight for a Worker (defense 2).
- Log every reward: player, NPC, credits, bonus.

## 6. Death and respawn

- At 0 HP, the player respawns in the **Commons Hall** with **30 HP**.
- Penalty: lose **10 credits**. Items are kept.
- Recovery
