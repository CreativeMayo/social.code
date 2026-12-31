---
tags: [vision, guardrails]
updated: 2026-12-12
---
# Socially aware design guardrails

The sketch draws a scale from 0 to 100 labelled *radiation*, a *social force requirement*, and an input box (*socially aware design*) that sorts consequences into financial, environmental and "enter your values". The network is designed according to the rules of the collective private ledgers. This note turns that into limits the code enforces.

## 1. Civil radiation: how far an effect reaches
Every action has a reach, from 0 (stays in your head) to 100 (everyone, forever).

| Reach | Example | Requirement before it happens |
| --- | --- | --- |
| 0 to 10 | A thought you say on a solo call | None |
| 10 to 30 | A rule written to your conscious layer | You hear it read back and say "I accept" |
| 30 to 60 | Sharing a conscious rule with someone in an exchange | Both people present and agreeing |
| 60 to 90 | Publishing to the air | Rule is conscious; group label given; 24-hour cool-off before it can enter a lore block |
| 90 to 100 | Lore adoption | A people's vote, or a jury vote for disputes, with quorum |

The higher the reach, the more *social force* (agreement, time, witnesses) it needs.

## 2. Physical radiation: minimise it
A personal value of the founder, and a design constraint:
- **A phone call, not an app.** No background data, no push notifications, no location.
- **Short calls.** Wrap-up prompt at 10 minutes, hard end at 12.
- **Works on a corded landline**, which means zero radio at the caller's end. Say so on the landing page.
- **Encourage speakerphone or a wired headset** in the call script for longer calls.
- **Hardware uses light, not radio.** See [[Hardware - light, salvage, one-of-ones]].

## 3. Attention: minimally stimulating
- No streaks, no "you've been missed" calls, no infinite anything.
- Outbound calls only for things the person asked for (a reminder, a promise check-in), only with consent, never 21:00 to 08:00.
- One question per turn. Silence is allowed.

## 4. Money: cost limits in the code
From the phone spec, enforced by the call engine ([[Architecture]]):
- Single-leg calls only. Never bridge out to a second number.
- Silence: "Are you still there?" after 10 s of dead air, hang up 15 s later.
- Max duration: wrap-up at 10 min, hard cut at 12.
- Spoken replies are one to three sentences.
- Outbound: answering-machine detection on, one retry per trigger, then a short SMS.
- A monthly budget guard: when the month's spend passes the budget, outbound stops and inbound calls get a shorter mode. See [[Cost Model and Break-even]].

## 5. Values input ("enter your values")
Communities can add their own guardrails as social code at `@layer public` under `air/guardrails/...`. They can tighten these limits, never loosen the ones above.
