# Quests

> Quests, rewards, quest progression

## 1. Main quests

| Quest | Type | Goal | Reward | Quest giver | Who can take
|---|---|---|---|---|
| **Defend the Protest** | Combat | Defend a protest by defeating Police | 10 credits, reputation+5 | Worker delegate | Workers, drifters |
| **Find a Supporter** | Political | Defeat 1 NPC delegate to make him support a law proposal | 6 credits, reputation+5 | Law maker | All |
| **Campaign for a law** (prerequisite: **Find a supporter**)| Political | Talk to the Law Maker and choose a law from the list | 6 credits, reputation+5 | Law maker | All |
| **Inside the Club** | Infiltration | Use the Forged ID to enter the Club | 12 credits, reputation+5 | Worker delegate | Workers, drifters |

---

## 2. Job Center quests (repeatable)

| Quest | Goal | Reward | Cooldown | Given by | Who can take
|---|---|---|---|
| **Delivery Shift** | Take the Parcel from the Job Center, deliver it to the Bartender | 4 credits | 1 min | Job clerk | All |

---
## 3. Reward types

| Type | Example |
|---|---|
| Credits | +8 credits |
| Reputation | +1 reputation |

---

## 4. Quest progression

### 4.1 Quest states

```
locked → available → active → completed → (cooldown → available, if repeatable)
```

| State | Meaning | What moves it forward |
|---|---|---|
| **locked** | Requirements not met (class, faction, rank) | Meeting the requirement |
| **available** | The giver NPC can offer it | `TALK giver` and accept |
| **active** | Accepted, progress is counted | Game events |
| **completed** | Reward given | Only the server decides this |
| **cooldown** | Repeatable quests wait | A timer |

### 4.2 Progression

- **Quest chains:** finishing "Find a Supporter" unlocks "Campaign for a Law" (`requires: [quest_id]` in the YAML).
- **Reputation rank (per player):** Newcomer → Regular → Insider. Each completed quest gives reputation points. Ranks unlock new quests, rooms or shop items. Later, "Insider" could be the rank needed to propose laws.

### 4.3 Completion validation

_TODO: confirm. Draft rules:_

check conditions → set state to `completed` or `cooldown` → give rewards → log and notify


