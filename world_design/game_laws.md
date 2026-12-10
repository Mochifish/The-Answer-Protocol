# Laws

> 5 starter laws, effects, voting flow

Each law changes the world meters when it passes. Meters go from 0 to 100 and are clamped.
Starting values: Wealth 50, Jobs 40, Fairness 40, Well-Being 40.

---

## 1. The 5 starter laws

| Law | What it does | Favored by |
|---|---|---|
| **Universal Basic Credit** | Every citizen receives a monthly payment | Commons |
| **Robot Tax** | Companies pay for every machine that replaces a worker | Roots, Commons |
| **Arbiter Budget Control** | The Arbiter decides how all public money is spent | Keepers |
| **Open Market Act** | Almost no rules for business | Founders |
| **Right to Human Work** | Some jobs can only be done by humans | Roots |

---

## 2. Effects on the meters

| Law | Wealth | Jobs | Fairness | Well-Being |
|---|---|---|---|---|
| Universal Basic Credit | −6 | −2 | +8 | +4 |
| Robot Tax | −8 | +6 | +5 | +1 |
| Arbiter Budget Control | +8 | −6 | −1 | −1 |
| Open Market Act | +10 | +3 | −7 | −3 |
| Right to Human Work | −7 | +8 | +1 | +2 |

---

## 3. Effects at each tick (while the law is active)

| Law | Change per tick |
|---|---|
| Universal Basic Credit | Wealth −1, Fairness +1 |
| Robot Tax | Jobs +1 |
| Arbiter Budget Control | Jobs -1, Wealth +1 |
| Open Market Act | Wealth +1, Fairness −1 |
| Right to Human Work | Jobs +1 |

---

## 5. Voting flow

1. A player talks to the **Law Maker** NPC and proposes a law from a short list.
2. Other players go to the **Assembly** and vote (using `TALK` choices).
3. A law passes when it gets at least `votes_needed` yes votes (2 for all starter laws).
4. When a law passes, the server applies its effects, broadcasts `Law passed: <name>`, and logs it.
5. A new law does not remove the previous ones, so tick effects add up (to decide: a limit on active laws).
