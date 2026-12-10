# Neo-Commons, 2150: Game Mechanism

> Rules and numbers of the game. 

## 1. Overview

We are in a country named **Neo-Commons**, in the year 2150. Automation has removed most jobs, corporations run infrastructure, an AI called **the Arbiter** manages resources, and people can augment their bodies and minds, if they can afford it.

Each player belongs to:

- a **social class**: Elite (20%), Worker (40%) or Drifter (40%)
- one of **5 factions**, which share different values, beliefs and goals for society

Each day, the Arbiter proposes a law. Each player gathers support from NPCs and other players, using credits, items and persuasion, to pass the laws that move society toward their faction's ideal. Every law changes the world meters, which in turn change what dangers and opportunities appear.

---

## 2. Goals

Three separate goals:

| # | Goal | Type |
|---|---|---|
| 1 | Keep all world meters **above 25**, otherwise the country is in danger | Shared survival |
| 2 | Help your faction **wins** when its meter goal is reached | Your score |
| 3 | Keep your character alive: enough credits to pay rent, HP above 0 | Personal pressure |

### Faction meter goals

| Faction | Goal |
|---|---|
| Keepers | Jobs 32 |
| Founders | Wealth 65 |
| Commons | Fairness 55 |
| Roots | Jobs 55 |

#### Rewards when a faction wins
For each win: +10 credits, +2 reputation for each member

The faction can win again only after the goal was lost and reached again, or after a cooldown (for example 30 minutes).

| Faction | Message |
|---|---|
| Keepers | "The Arbiter pays an efficiency dividend." |
| Founders | "Profit share for all shareholders." |
| Commons | "The Commons Hall distributes supplies." |
| Roots | "The community holds a feast." |


### When a meter is below 25

| Meter | Consequence | Why |
|---|---|---|
| **Wealth** | Rent ×2, item prices +50% | The economy is failing |
| **Jobs** | Job Center pays half | Fewer jobs available |
| **Well-Being** | HP −10 | The population is unhealthy |

---

## 3. Game loop

```
Earn credits → buy influence or items → convince others → pass a law → see the meters change → new problems appear
```

---

## 4. World meters

All meters go from 0 to 100. **Higher is better.**

| Meter | Meaning | Starts at |
|---|---|---|
| **Wealth** (GDP) | How much the economy produces | 50 |
| **Jobs** | How many people have jobs | 40 |
| **Fairness** | How equal society is | 40 |
| **Well-Being** | How happy and healthy people are | 40 |

### How the meters change

- **When a law passes:** the meters change by fixed amounts.
  Example: "Robot Tax" passes → Wealth −5, Jobs +8, Fairness +6.
- **Tick (server timer):** every period (for example 10 min), the Arbiter applies the current laws again.
  Example: with a pro-industry law, Wealth +1 and Fairness −1 each tick.

---

## Player settings

Each player will be assigned to a class (random) and a faction (assigned by the Arbiter in the beginning of the game, depending on their answers based on the four axes below).

Each player will have their own credits, HP, and reputation.

Among them, credits and HP need to be higher than 0 to ensure their own survival. Credits can be used to purchase items. Reputation is needed to reach certain levels in order to unlock specific quests.

### 5. Classes

| Class | Share of players |
|---|---|
| Elite | 20% |
| Worker | 40% |
| Drifter | 40% |

---

### 6. Factions

| Faction | Beliefs | Strength | Flaw |
|---|---|---|---|
| **Keepers** | AI is smarter, let AI run society | Efficient, stable | Nobody can appeal decisions, people lose jobs and meaning |
| **Founders** | Own, build and sell technology, profit centered | Innovation, growth | Wealth concentrates, social inequality |
| **Commons** | Everything is shared and decided together | Fair, sense of belonging | Slow, risk of stagnating |
| **Roots** | Against technology, humans first | Meaning, community | Falls behind |
| **Unaligned** | Do not identify with any faction | Free | No allies |

---

### 7. Ideology

Four axes, each from −10 to +10.

| Axis | −10 | +10 |
|---|---|---|
| **Control** | Strong central authority | Self-rule |
| **Property** | Everything shared | Everything private |
| **Change** | Tradition | Progress |
| **Technology** | Human-first | Machine-first |

#### Faction centers

| Faction | Control | Property | Change | Technology |
|---|---|---|---|---|
| Keepers | −8 | −4 | +6 | +9 |
| Founders | +2 | +9 | +8 | +5 |
| Commons | +7 | −8 | +2 | 0 |
| Roots | +3 | −2 | −8 | −9 |
| Unaligned | starts at 0 | 0 | 0 | 0 |

#### Faction assignment

The Arbiter asks the player one question per axis. The faction with the nearest center wins:

```
distance² = (c − c_f)² + (p − p_f)² + (ch − ch_f)² + (t − t_f)²
```

If the smallest distance² is above a threshold (for example 64), or if the player chooses to be Unaligned, the player is **Unaligned**.

---

### 8. Rent
Payment interval: Every 10 min

| Class | Initial amount | Rent cost
|---|---|---|
| Elite | 100 | 5 |
| Worker | 60 | 3 |
| Drifter | 30 | 1 |

### 9. Reputation
| Rank | Reputation needed |
|---|---|
| Newcomer | 0 | 
| Regular | 5 | 
| Insider | 10 | 