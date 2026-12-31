# 04 / A machine you can start up again

**The founder’s premise.** When two people meet, neither starts by typing in a box. A person consciously builds something that can produce the narrative they want at that moment. It remains theirs to adjust and fire again. Some of these social organisms can keep working when their owner goes offline.

## The first minute

Ari and Bea are looking at a shared problem. A workshop tool has broken. Ari wants a chance to repair it before the group votes on a replacement. Bea feels that she has been doing all the work.

Ari hears the question raised by the match. The interface offers a connection, an objection, a focus and a possible agreement. Ari brings the objection forward, holds it for a beat, connects it to a turn for each person and sets the output to a private rehearsal. Turning up the weight of mutual responsibility changes the draft. Ari can listen, inspect the pieces, change a connection or let the signal die away.

> I’d like the first chance to fix the shared tool. Could we split the work and each take a turn to reply before we decide?

That sentence is one firing. The thing Ari saves is **Offer a repair**, the arrangement that made it. Bea might build a completely different response. She can decline. An unanswered proposal stays a proposal.

## A signal path you can play

```text
shared question ────────────────────────────┐
objection → strength → fading memory → gate ├→ choose terms → render → preview
my aim ─────────────────────────────────────┘                         │
              refusal or withdrawal → stop                 separate share choice
```

| Part | What the person controls | What the runtime does |
| --- | --- | --- |
| Source | Select an event, a gesture, a spoken intention or a stored rule. | Check provenance, scope and permission. |
| Connection | Wire the objection into the offer. | Pass a typed value along an edge. |
| Gain | How strongly should this matter? | Scale a continuous input. |
| Memory | Should it linger for a beat, a minute or a day? | Retain and decay state on an agreed clock. |
| Gate | How much is enough? What must stop it? | Compare with a threshold and honour vetoes. |
| Terms | Set the aim, bounds, audience and sequence. | Select permitted clauses and fill known slots. |
| Voice | Listen, use a symbol, a gesture or a written result. | Render one narrative and show its origin. |
| Output | Save privately, offer to the other person or cancel. | Check the specific effect again and record its receipt. |

This interpretation of “analogue” uses continuous strength, timing and feedback. A finger held longer can keep a signal alive. Releasing it lets the signal weaken. An objection can interrupt a pending output. The earlier hand vocabulary lends itself to this. Touching the thumb to the index can mean focus, middle conflict, ring connection and pinky agreement. The thumb actuates the gesture. A gesture should specify exactly which action it would accept.

**Example values.** An objection arrives at strength .80. The gain is .75, with a ten-minute half-life. After t minutes the level is .80 × .75 × 2^(-t/10). The gate opens at .50 or above. At arrival .60 clears the gate. Ten minutes later .30 is too low. A fresh event or an intentional change can make the same machine useful again. These numbers illustrate one design. Other machines can combine signals, compare, group, sort, sequence, oscillate or rest.

## Same encounter, three aims

| Aim | Generated draft |
| --- | --- |
| Fair to both | I’d like the first chance to fix the shared tool. Could we split the work and each take a turn to reply before we decide? |
| Favour my position | Could I try the repair first and have until Friday to report back? |
| Advance the axiom | Before a vote, could everyone affected be offered a turn, including the option to pass? |

Each rendering comes from visible choices. A user can reuse a machine that drafts a default agreement. Other people can counteroffer or decline. Keep draft, shared offer and mutual acceptance distinct. If a representative can edit a term under a trust rule, record who changed it and which revision the parties saw. Changing a term invalidates earlier approvals for that draft.

## What persists

Save a stable machine ID, author, revision, layout, connections, input types, settings, clause library, state, scope, permitted outputs, required policy revisions and version history. Separate the design from its individual runs. Let a person duplicate a machine, roll back its design, pause or retire it, inspect prior outputs and erase eligible private history.

Each run records a unique event, machine revision, permitted input references, release, state before and after, outcome and a reason. Keep raw conversation out of the default record. Read an old agreement under the rules and terms in force at the time. Recheck current permissions before using it again.

Constrain feedback loops with a tick delay, maximum firings, a cooldown, resource limits and a stop control. A perpetual game such as the one imagined in 05c can keep its state indefinitely while consuming no work between events. Test two machines that each answer the other. They should come to rest or be paused.

## Firing while offline

The owner can explicitly arm a particular revision for a particular purpose. For example, “For the next day, if an authorised objection arrives in this workshop, make me one private draft per event.” That requires the server to hold a runnable copy or a delegated subset while the device sleeps.

1. An allowed event arrives. Check the owner, machine revision, event kind, group, expiry, cancellation and release.
2. Claim a unique run for that event and revision. Evaluate approved inputs in an isolated worker with no general messaging permission.
3. Recheck the grant and current policy when committing the result. Save the private draft and receipt together. A retried event returns the original outcome.
4. On reconnect, show what fired, why, what was visible, what stayed private and a pause control. An expired or revoked grant stops further effects, even for queued work.

A future community could define a narrow authority to send certain messages. That would need specific owner permission, recipient permission, delivery limits and a way to withdraw. The example grants **private drafts only**. It never signs an agreement, votes, publishes or impersonates a live person.

## The 64% question

In the brief’s example, when user A encounters rebuttal 123, machine XXX fires and produces narrative ii. To examine that claim, first define an opportunity. Count distinct eligible events of that type, in the same scope and time window, where that revision was available. Include occasions when A could have fired the machine and chose not to. Separate assisted, autonomous and manual firings.

Suppose 16 of 25 comparable manual opportunities led A to fire XXX. The observed rate is 64%. If only 12 of those 16 produced narrative ii, the share of all opportunities producing ii through XXX is 12/25, or 48%. The conditional share among firings is 12/16, or 75%. These are invented observations for explanation. They do not measure a real user or establish a forecast.

With opt-in history, the server could suggest the machine next time and explain the sample. Show the count and window, suppress predictions when evidence is thin, separate versions, let the user correct or clear history, and expire old evidence. Log whether the suggestion itself influenced the outcome. A likelihood grants no authority to run anything. A machine can be authorised with no history, and a 100% history can still require silence.

Notebook anchors include 04, 05c, 05cc, 05e, 06, 08 and 10.
