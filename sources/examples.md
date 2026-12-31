---
tags: [vision, social-code, examples, draft]
updated: 2026-12-12
task: D-308
---
# Social code examples

Small rules you can copy, change and say out loud. Each one gives the words a caller would use, then the code the line hears. The words and the code say the same thing. They start with one clause and get richer as the scales grow. See [[Social Code v0]] for the grammar and [[Social Scales]] for the scales.

## How to read them

The basics:
- `rule name:` opens a rule. Every rule needs at least one `when` and one `then`.
- `when` is the thing that happens. `then` is what follows, in order, top to bottom.
- `I` is always you, the caller. `I.accept` means you accepted.
- `line` is the phone line itself. `line.say "..."` is the line speaking to you.
- `WE` is the people in the room together. `WE.accept` means everyone in the room accepted.
- `someone` is any other person on the call.

Blanks and values:
- A bare word like `topic` is a **blank**. It catches whatever was said and carries it into the `then` lines. If you catch something, use it.
- A word in quotes, like `"hello"`, must match exactly.
- You can mix them: `someone.says "compare" topic` matches "compare", then catches the next thing said as `topic`.
- Numbers carry a unit set by the action. The glossary lists each one.

Labels on top of a rule:
- No `@scale` means scale 0: just you and the line. `@scale ss1` and up open the rule to more people.
- `@layer` says where the rule lives in your ledger. Default is `conscious`: private, but you have looked at it.
- `@group` files the rule under a public label, like a folder path. It only matters once a rule is published.

Two more:
- Two `when` lines mean **either one**. The first that matches fills the blanks.
- Rules carry upward. Anything written for two people still holds in a group.

The sections map to the scales like this: **Scale 0** is ss0 (you alone), **One-to-one** is ss1 (two), **Mediation** is ss2 (three), **Small group** is ss3 (4 to 12), **Public space** is ss4 (13 and up).

## Glossary

Built into Social Code v0:

| Name | Kind | Meaning |
| --- | --- | --- |
| `I.accept`, `I.begin`, `I.identify`, `I.publish`, `I.retract`, `I.ask` | event | Things you say on the call |
| `I.focus`, `I.object`, `I.connect` | event | Keys 1, 2, 3 (or the hand signs). `I.accept` is key 4 |
| `someone.says` | event | Another person said something |
| `WE.meet` | event | Two people got connected. Its blank is the topic |
| `WE.leftEar.speaks` | event | In-person pair, one ear each |
| `ledger.write` | action | Add a line to your own ledger. Only you see it |
| `WE.remind N` | action | Remind you in N **hours**. Only if you said yes to calls, never 21:00 to 08:00 |
| `game.begin` | action | Start the scale 0 game |
| `discovery.force`, `discovery.offer` | action | Raise a rule you never looked at. Force puts it on the table. Offer asks first |
| `lore.propose` | action | Put a published rule forward for Sunday's lore |

Proposed for the example library (the parser accepts any dotted name; the runner in T-107 will add these, each with its limits):

| Name | Kind | Meaning |
| --- | --- | --- |
| `line.say` | action | The line speaks. Kept within call limits |
| `line.quiet` | event | Nobody else is playing right now |
| `WE.accept` | event | Everyone in the room pressed accept |
| `WE.rightEar.hears` | action | Play into the other ear |
| `room.opens`, `room.leave`, `room.silence N` | event / action | A room starts; you leave it; nobody spoke for N **seconds** |
| `focus.hold` | action | Keep a thought in front of you for the rest of the call |
| `challenge.give`, `streak.count`, `role.deal`, `role.swap` | action | The playful bits: dares, streaks, roles |
| `compare.answers` | action | Everyone answers the topic, then hears where they differ |
| `sequence.turns N`, `sequence.roundrobin`, `sequence.pause N` | action | N turns each; once round in order; quiet for N **seconds** |
| `sort.ideas`, `sort.turns` | action | Put ideas, or speakers, in order by a value |
| `group.add` | action | Put an idea in a pile with similar ones |
| `mediator.restate`, `mediator.decide` | action | The third party says it back, or makes the call |
| `vote.people`, `vote.jury`, `vote.passed` | action / event | A vote of everyone; a vote of a jury drawn from the group; a vote that passed |
| `preserve.agreement` | action | Keep an agreement so it counts in later calls |
| `publish.confirm` | action | Read the rule back and wait for a second "publish" |
| `limit.check` | action | Refuse public rules that are too long or break a guardrail |
| `lore.read` | action | Read a lore block aloud |

Nothing here moves funds or calls anyone without their yes.

## Scale 0

Just you and the line. Learn one clause at a time here.

### start_playing
"When I accept, the game begins."
```socialcode
rule start_playing:
  when I.accept
  then game.begin
```

### morning_question
"When I begin, the line asks who I am today."
```socialcode
rule morning_question:
  when I.begin
  then line.say "who are you today?"
```

### keep_my_answer
"When I name myself, write it down and read it back to me."
Your first blank: `answer` catches what you said.
```socialcode
rule keep_my_answer:
  when I.identify answer
  then ledger.write "today I am" answer
  then line.say "today you are" answer
```

### focus_and_echo
"When I press 1 on a thought, the line reads it back and holds it for the rest of the call."
```socialcode
rule focus_and_echo:
  when I.focus thought
  then line.say thought
  then focus.hold thought
```

### quiet_day_discovery
"When nobody else is on the line, offer me one rule I've never looked at."
Your first non-person trigger: the line itself noticed it's quiet.
```socialcode
rule quiet_day_discovery:
  when line.quiet
  then discovery.offer
```

### draft_a_rule
"When I accept a rule I made up, keep it private in my conscious layer."
Your first `@layer`. Conscious means: yours, examined, seen by nobody else unless you share it.
```socialcode
rule draft_a_rule:
  @layer conscious
  when I.accept rule_text
  then ledger.write "rule" rule_text
  then line.say "it's yours. only you can hear it."
```

### argue_back
"When I object or ask about a rule, note it and ask if I want to change it."
Your first pair of `when` lines. Either one fires the rule.
```socialcode
rule argue_back:
  when I.object point
  when I.ask point
  then ledger.write "comment" point
  then line.say "noted. want to change the rule?"
```

### daily_dare
"When I say dare, give me one small challenge for today."
```socialcode
rule daily_dare:
  when I.ask "dare"
  then challenge.give "spot one rule you follow without thinking. call back and name it."
```

### keep_the_streak
"When I call back after a dare, tell me how many days in a row I've played."
```socialcode
rule keep_the_streak:
  when I.identify "dare done"
  then streak.count "days"
  then line.say "that's your streak. don't break it tomorrow."
```

### mind_your_own_ledger
"When I ask to hear someone else's ledger, the line says no."
A guardrail you can hear. The action refuses anyway; this rule just says why.
```socialcode
rule mind_your_own_ledger:
  when I.ask "read their ledger"
  then line.say "no. their ledger is theirs, same as yours is yours."
```

## One-to-one

Two people, each on their own call. The question is: who are we?

### ask_before_meeting
"When I press 3, ask me first: meet someone, or keep going alone?"
Your first `@scale`. From here up, other people exist. Nobody gets joined without saying yes.
```socialcode
rule ask_before_meeting:
  @scale ss1
  when I.connect
  then line.say "someone else is playing. want to meet them, or keep going alone?"
```

### say_hello
"When the other caller says hello, the line answers: it's me."
```socialcode
rule say_hello:
  @scale ss1
  when someone.says "hello"
  then line.say "it's me"
```

### note_for_the_next_caller
"When I say leave a note, save it for whoever calls next."
Two people, just not at the same time.
```socialcode
rule note_for_the_next_caller:
  @scale ss1
  when I.ask "leave a note" note
  then ledger.write "note" note
  then line.say "the next caller will hear it"
```

### meet_on_a_blind_spot
"When we meet, our topic is a rule one of us never looked at."
```socialcode
rule meet_on_a_blind_spot:
  @scale ss1
  when WE.meet topic
  then discovery.force topic
```

### compare_notes
"When you say compare and a topic, we both answer and hear where we differ."
Your first quote-plus-blank: "compare" must match, `topic` catches the rest.
```socialcode
rule compare_notes:
  @scale ss1
  when someone.says "compare" topic
  then compare.answers topic
  then line.say "that's where you two differ on" topic
```

### pinky_promise
"When we both accept a promise, write it down and remind us in 24 hours, if we said yes to calls."
Your first number. For `WE.remind` it means hours.
```socialcode
rule pinky_promise:
  @scale ss1
  when WE.accept promise
  then ledger.write "promise" promise
  then WE.remind 24
```

### one_ear_each
"When our left ear speaks, our right ear hears it."
Your first `@group`: a public label for the rule, if it's ever published.
```socialcode
rule one_ear_each:
  @scale ss1
  @group air/in-person/we
  when WE.leftEar.speaks message
  then WE.rightEar.hears message
```

### swap_seats
"When one of us says swap, the asker becomes the answerer."
```socialcode
rule swap_seats:
  @scale ss1
  when someone.says "swap"
  then role.swap "asker" "answerer"
  then line.say "switch. now you ask the questions."
```

## Mediation

Two people and a third: a person or the line. The question is: how do we settle this?

### hear_both_sides
"When one of us objects, the mediator gives each side one turn, objector first."
```socialcode
rule hear_both_sides:
  @scale ss2
  when I.object claim
  then sequence.turns 1
  then line.say "one turn each. the objector goes first."
```

### mediator_restates
"When someone states a claim, the mediator says it back and checks it."
```socialcode
rule mediator_restates:
  @scale ss2
  when someone.says "my claim is" claim
  then mediator.restate claim
  then line.say "did I get that right?"
```

### cool_off
"When someone says too loud, or stop, pause for a minute."
For `sequence.pause` the number means seconds.
```socialcode
rule cool_off:
  @scale ss2
  when someone.says "too loud"
  when someone.says "stop"
  then sequence.pause 60
  then line.say "one minute of quiet. then we go on."
```

### mediator_decides
"If we're stuck, the mediator makes the call, and we can ask why."
One mediator decides. That's not a jury; juries come later, in public.
```socialcode
rule mediator_decides:
  @scale ss2
  when someone.says "we're stuck" issue
  then mediator.decide issue
  then line.say "the mediator decides. ask why if you want."
```

### settle_and_write
"When we both accept the deal, write it down with the mediator as witness."
```socialcode
rule settle_and_write:
  @scale ss2
  when WE.accept deal
  then ledger.write "settled" deal
  then ledger.write "witness" "mediator"
```

### leave_any_time
"When I say leave, take me out. Nothing I didn't share goes with them."
```socialcode
rule leave_any_time:
  @scale ss2
  when I.ask "leave"
  then room.leave
  then line.say "you're out. they keep only what you said out loud."
```

## Small group

Four to twelve people, taking turns. The question is: what do we keep?

### take_turns
"When the room opens, go round once in order."
```socialcode
rule take_turns:
  @scale ss3
  when room.opens
  then sequence.roundrobin
  then line.say "one at a time. you'll hear your name."
```

### secret_keeper
"When the room opens, one person is secretly dealt the keeper: they must defend one rule, and we guess who."
```socialcode
rule secret_keeper:
  @scale ss3
  when room.opens
  then role.deal "keeper"
  then line.say "one of you is the keeper. find them before the vote."
```

### sort_the_ideas
"When someone says sort by a value, rank our ideas by it."
Change the value, change the order. Rock beats bread on hardness, not on lunch.
```socialcode
rule sort_the_ideas:
  @scale ss3
  when someone.says "sort by" value
  then sort.ideas value
  then line.say "here they are, ranked by" value
```

### group_the_ideas
"When someone says sounds like, put that idea in the pile with its twin."
```socialcode
rule group_the_ideas:
  @scale ss3
  when someone.says "sounds like" idea
  then group.add idea
  then line.say "that one joins the pile"
```

### quiet_voice_first
"When the room goes quiet for ten seconds, whoever has spoken least goes next."
```socialcode
rule quiet_voice_first:
  @scale ss3
  when room.silence 10
  then sort.turns "fewest turns first"
  then line.say "someone who hasn't said much gets the floor"
```

### keep_vote
"When someone asks keep this, we all vote: 4 to keep, 2 to object."
```socialcode
rule keep_vote:
  @scale ss3
  when someone.says "keep this?" rule_text
  then vote.people rule_text
  then line.say "press 4 to keep it, 2 to object"
```

## Public space

Thirteen and up, in the air. The question is: what is true here?

### publish_my_rule
"When I say publish, read it back and wait for me to say publish again."
`@layer conscious` is on purpose: you can only publish a rule you've already looked at. Publishing moves it from conscious to the air.
```socialcode
rule publish_my_rule:
  @scale ss4
  @layer conscious
  @group air/promises/kept
  when I.publish rule_text
  then publish.confirm rule_text
  then line.say "say publish again to put it in the air. or hang up and it stays yours."
```

### short_rules_only
"When I publish, the line checks it's short and fair, or sends it back."
```socialcode
rule short_rules_only:
  @scale ss4
  when I.publish rule_text
  then limit.check rule_text
  then line.say "one breath long, no names, no calls to strangers. or it stays private."
```

### take_it_back
"When I retract, mark it withdrawn. Keep the history."
```socialcode
rule take_it_back:
  @scale ss4
  when I.retract rule_text
  then ledger.write "retract" rule_text
  then line.say "withdrawn. the record stays."
```

### propose_to_lore
"When a vote passes on a rule, put it forward for Sunday's lore."
Your first rule triggered by a vote, not a person.
```socialcode
rule propose_to_lore:
  @scale ss4
  @layer public
  @group air/lore/sunday
  when vote.passed rule_text
  then lore.propose rule_text
```

### lore_reading
"When I begin on a Sunday, read me this week's lore."
```socialcode
rule lore_reading:
  @scale ss4
  @layer public
  @group air/lore/sunday
  when I.begin "sunday"
  then lore.read "latest"
  then line.say "that's this week's lore. agree, object, or ask."
```

### public_dispute
"When I object to a published rule, a jury drawn from its group decides."
```socialcode
rule public_dispute:
  @scale ss4
  @layer public
  @group air/disputes
  when I.object rule_text
  then ledger.write "comment" rule_text
  then vote.jury rule_text
```
