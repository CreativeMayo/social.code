---
tags: [vision, social-code, spec]
updated: 2026-12-12
version: v0
---
# Social Code v0

Social code is the pseudocode between human speech and the agents' code ([[Abstraction Stack - vibe to binary]]). It is small enough to say out loud and strict enough for a machine to run. The parser and runner are built by tasks T-106 and T-107 in [[Build Plan]], and this note is their specification: if the note and the code disagree, the note wins until someone changes the note.

## A first taste
```socialcode
# Define yourself (sketch 06)
rule define_yourself:
  when someone.says "hello"
  then I.say "it's me"

rule begin_game:
  when I.accept
  then game.begin

# A pinky promise made on the phone
rule pinky_promise:
  @scale ss1
  @layer conscious
  when I.accept
  then ledger.write "promise" "call you tomorrow"
  then WE.remind 24

# Two people, one ear each (sketch 08)
rule we_listen:
  @scale ss1
  @group air/in-person/we
  when WE.leftEar.speaks message
  then WE.rightEar.hears message
```

Spoken, the last rule is: *"When our left ear speaks a message, our right ear hears it."* The line reads code back in plain speech like that; people never have to say the dots.

## Grammar
```text
program      := line*
line         := blank | comment | rule_header | clause
comment      := optional indent, then "#", then anything (own line only)
rule_header  := "rule" NAME ":"                (starts at column 0)
clause       := INDENT ( annotation | "when" call | "then" call )
annotation   := "@scale" SCALE | "@layer" LAYER | "@group" GROUP
call         := DOTTED arg*
arg          := STRING | NUMBER | DOTTED

NAME   := [a-z][a-z0-9_]*
DOTTED := [A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*
STRING := "..." (double quotes, no escapes, no newline)
NUMBER := -?[0-9]+(\.[0-9]+)?   (int if no dot, else float)
SCALE  := ss0 | ss1 | ss2 | ss3 | ss4
LAYER  := unconscious | conscious | public
GROUP  := [a-z0-9_-]+(/[a-z0-9_-]+)*
INDENT := one or more spaces or tabs
```

Rules for a valid program:
- A clause line must belong to the rule above it; a clause before any rule is an error.
- Every rule needs at least one `when` and at least one `then`.
- Rule names are unique in a program.
- Defaults: `@scale ss0`, `@layer conscious`, no groups. `@group` may repeat.
- Errors are reported with a 1-based line number.

## Meaning
- **Events** have a target (`someone.says`) and arguments (`"hello"`).
- A `when` matches an event if the targets are equal and each `when` argument matches the event argument in the same position. Extra event arguments are ignored.
  - A string or number must be equal.
  - A bare name (like `message`) is a **variable**: it matches anything and remembers the value.
- Several `when` lines mean *any of these*. The first one that matches supplies the variables.
- `then` lines run in order. A variable in a `then` is replaced by its remembered value.
- **Scales carry upward.** A rule written for ss1 also applies at ss2, ss3 and ss4, but not at ss0. See [[Social Scales]].

## Discovery
The only way an unconscious rule becomes conscious is discovery, and discovery is always run by social code ([[Ledgers - air, conscious, unconscious]]). Forced discovery is raised by the situation; optional discovery is offered.
```socialcode
# Forced: when two people meet, the topic is something one of them never looked at
rule meeting_topic:
  @scale ss1
  when WE.meet topic
  then discovery.force topic

# Optional: alone on a quiet day, the line offers one
rule quiet_day:
  when I.begin
  then discovery.offer
```

## Groups
Group labels are lowercase paths: `air/sport/football`. Each `/` goes one level down, like `<h1>` to `<h2>`. A group's parent is the path without its last part. Labels are public even when you cannot see the rules inside.

## Layers
`@layer` says where a rule lives in its author's ledger ([[Ledgers - air, conscious, unconscious]]). A rule can only be published from `conscious`. A `conscious` rule can still **run** inside an exchange before it is published, if its holder brings it (a step of faith, [[Steps of Faith]]). The runtime refuses to run a `public` rule that was never published.

## Built-in targets (v0)
| Target | Kind | Meaning |
| --- | --- | --- |
| `someone.says` | event | Any other person said something |
| `I.accept`, `I.begin`, `I.identify`, `I.publish`, `I.retract`, `I.ask` | event | Spoken commands, detected from speech |
| `I.focus`, `I.object`, `I.connect` (and `I.accept`) | event | Hand signals or keypad keys 1, 2, 3 (and 4); see [[Hardware - light, salvage, one-of-ones]] |
| `WE.leftEar.speaks`, `WE.rightEar.speaks` | event | In-person pair, one ear each |
| `I.say` | action | Speak a line on the call |
| `ledger.write` | action | Append a note to the caller's ledger |
| `WE.remind` | action | Schedule an outbound reminder in N hours (needs outbound consent) |
| `game.begin` | action | Start the scale-0 game |
| `lore.propose` | action | Put a published rule forward for the next lore block |
| `WE.meet` | event | Two people are connected (scale 1 and up); its argument is the topic |
| `discovery.force` | action | Raise a rule that is unconscious to one or both people as the topic now |
| `discovery.offer` | action | Offer one unconscious rule; the caller chooses whether to hear it |

## What social code may not do
- Move money, or promise money.
- Read anyone's unconscious or conscious layer without their consent.
- Call anyone who has not opted in to outbound calls, or call between 21:00 and 08:00 their time.
- Make the line talk for more than the call limits allow ([[Socially Aware Design Guardrails]]).
These are enforced by the actions, not by trusting the code.

## Examples to build on
The library of examples grows in task D-308; the status simulation's rules in D-309. Both are checked by running them through the parser.
