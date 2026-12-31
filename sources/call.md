---
tags: [product]
updated: 2026-12-12
---
# How a call builds social code

One inbound call at scale 0, start to finish. Times are illustrative.

```mermaid
sequenceDiagram
  participant You
  participant Line as The line (orchestrator)
  participant L as Your ledger
  You->>Line: dial (caller ID +4477...)
  Line->>Line: look up caller, open audio stream
  Line-->>You: "Hi Sam, what can I help you with today?"
  You->>Line: "Who am I today?"
  Line-->>You: "Today's question: what did you defend this week?"
  You->>Line: "If someone says hello, I say it's me."
  Line-->>You: reads back the rule, asks "Accept?"
  You->>Line: "I accept" (or thumb + pinky, key 4)
  Line->>L: append conscious rule (hash-chained)
  Line-->>You: *click* (saved earcon)
  You->>Line: "Publish that under friends"
  Line->>L: append publish entry, group air/friends
  Line-->>You: *two-tone* (published earcon)
  You->>Line: hang up
  Line->>L: post-call summary as a conscious note
```

## Step by step
1. **Ring and answer.** One or two rings. The caller is looked up by E.164 number ([[Architecture#Modules]]: `ww.phone`, `ww.callers`).
2. **Greeting.** Known caller: *"Hi Sam, what can I help you with today?"* Unknown caller: *"Hi, this is Worthy Winners. Who am I speaking to?"*, which is "define yourself" (sketch 06).
3. **The scale-0 game.** Today's pair of questions, a different pair each day (`ww.greeting.scale0_prompt`). The line may also *offer* a discovery: a community rule the caller lives by but has never looked at. Optional: they can say no. (At scale 1 and up, discovery can be *forced*: when two people meet, the topic can be a rule unconscious to one or both. See [[Ledgers - air, conscious, unconscious]].)
4. **Speaking a rule.** The caller says a rule in plain words. The line turns it into social code ([[Social Code v0]]), reads it back in plain speech, and asks for acceptance.
5. **Accepting.** "I accept", or the pinky contact on the glove, or key 4. The rule is written to the conscious layer. A short *click* confirms (see the audio cues in [[Design Brief - IKEA-style visual language]]).
6. **Interrupting.** Talk over the line at any time and it stops (barge-in).
7. **Publishing.** "Publish that under friends." Only conscious rules can be published; the group label is required ([[Ledgers - air, conscious, unconscious]]).
8. **Limits.** After 10 s of silence: *"Are you still there?"* 15 s more and the call ends kindly. At 10 minutes, a wrap-up line; at 12, the end. ([[Socially Aware Design Guardrails]])
9. **After the call.** A summary is written as a conscious note. Next call, the line remembers.

## Outbound calls
Only for things the caller asked for: a reminder from `WE.remind`, a promise check-in, a lore-Sunday reading they opted into.
- Never 21:00 to 08:00 local; consent required (UK PECR rules for automated calls; see [[Human Tasks]]).
- Answering-machine detection: voicemail means hang up (or a 10-second recorded note), one retry, then a short SMS.
- Opening line states the reason: *"Hi Sam, calling with your 9 AM check-in. Ready when you are."*
