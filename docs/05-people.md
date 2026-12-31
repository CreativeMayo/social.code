# 05 / Exploring, meeting, and being several people

**Status.** The founder's direction covers personal exploration, several characters per person, personal topology, a topic instead of a chat box, and machines that go on working. How each one works here is proposed. The example covers a solo project, characters, topics and one offline machine.

People shape the rules in two ways. They explore on their own, and they meet. This chapter follows one person through both.

## Alone first

The notebook is firm about this (sketch 07). The place must be worth visiting at scale zero, with nobody else around.

Alone, a person has a project with one member. They take an axiom that bothers them, or state one of their own. They try it on invented situations, watch what agents would do with it, and change it. In the example, a character called Nightjar does this for three revisions.

| Revision | What Nightjar had worked out |
| --- | --- |
| 1 | "Strangers should meet more often than friends." Just the sentence. |
| 2 | A stranger is anyone outside the room. Too loose, because it includes friends who happen to be elsewhere. |
| 3 | A stranger shares no project with anyone in the room. Published. |

Nobody saw revisions 1 and 2. Once 3 was public, Who Meets took it as an axiom, and it now helps decide who is asked into other people's arguments. That is how private exploration reaches the network. Most of it never will, and it does not have to.

A good solo session needs only a few things: an axiom to push against, a situation to try it on, a way to hear the result, and somewhere to keep it.

## Several characters

A character is a name a person works under. It has its own axioms, projects, standing and private ledger. A person might have a main, an alt for ideas they are not ready to be known for, and a pen name with ten years behind it.

- **Standing belongs to the character.** Trust earned in Plain Words does not follow a person into Shared Tools, or across to their alt.
- **The link is private.** No page shows that two characters are the same person. No server in this design keeps a list of who is who.
- **The link can still leak.** Writing style, timing and the company someone keeps can give it away. The person should be warned about that, and the network should never offer to guess.
- **Being blocked follows the person as far as it can.** That pulls against the last two points and is not solved here.

The founder's comparison was that a person can have several axioms the way a player has several characters. That could mean one axiom to each character. We let a character hold more than one, and a person who prefers one each can work that way. It is an open choice.

## Where a character stands

In the founder's words, defining an axiom gives a person an n-dimensional topology, and their personal_key leaves an impression on social.space. In the network this has a plain meaning. A character's topology is everything they are connected to: their axioms, the projects they work in, what those projects stand on, and which readings they live under. Each axiom opens more directions to move in.

social.space is what you get when all those positions are laid over each other. Two characters are near when they stand on some of the same ground. It has nothing to do with physical location.

A community can still measure nearness with numbers, if it wants to. The earlier design compared two people on urgency, openness and fairness. That is now one matching rule among many, and belongs to whichever project chooses it.

## A meeting has a topic

Two characters live under the same axiom and read it differently. That is a topic. Odile at Shared Tools and Bao at Shipping Terms both stand on Right of Reply. At one, a person gets two days and their own language. At the other, ten days of silence is a yes. They have something to talk about, and neither had to think of an opening line.

1. **Something raises it.** Two agents disagree, a person objects, or two readings overlap.
2. **A matching rule says who is asked.** It comes from a project like Who Meets, and people can change it.
3. **Each person is asked.** Strangers are only asked if they have said they are open to it. Anyone can decline, and the others are not told who or why.
4. **The topic opens.** People see the axiom, the two readings and the case. They do not see an empty box to type in.
5. **They build something.** It could be a proposed reading, a case, an agreement, a fork, or nothing.

The scales from the notebook still hold. **ss0** is alone. **ss1** is two people. **ss2** adds a mediator. **ss3** is a small group. **ss4** is public. A promise made between two people still counts in a larger room. What they said to each other does not travel with it.

## Building an answer

The founder's prompt was to make creating a narrative more like shaping an analogue signal than typing, and more satisfying than building a factory in Factorio. So a person answers a topic by building a small machine that produces the answer they want at that moment.

```text
what happened ─→ how strongly I feel it ─→ how fast that fades ─→ is it enough? ─→ my words ─→ preview
```

| Part | What a person decides |
| --- | --- |
| Source | Which event, gesture or spoken line sets it off |
| Gain | How much this matters to me |
| Fade | Whether it lingers for a minute or a week |
| Gate | How much is enough to answer at all |
| Words | What I want to come of it: fair to both, good for me, or true to the axiom |
| Output | Keep it, offer it, or let it go |

The person hears the result, turns something up, and listens again. Hands can do this too. In the earlier notes a thumb touching the index finger means focus, the middle finger conflict, the ring finger connection and the little finger agreement.

The machine is kept. It is social.code like everything else here, in a project with one member and nothing published. Here is the one Tomas built.

```socialcode
rule answer_while_away:
  @scale ss1
  when turn.offer me topic
  then signal.gain 0.75
  then signal.fade 10
  then signal.gate 0.5
  then reply.draft "I'd like the first chance to mend it. Could we split the work and each answer before we decide?"
```

An objection arrives at strength .80. The gain makes it .60, which passes the gate. Ten minutes later it has faded to .30 and the machine stays quiet. A machine that turns out to be fair and useful can be published, and somebody else's project can take it as an axiom.

## While you are away

A person can arm a machine so that their own agent runs it when they are offline. In the example it saves one private draft, for the projects, revision and dates Tomas chose. It cannot send, sign or vote. If he changes the machine, he has to arm it again.

The founder's note says the servers come to know how likely a machine is to fire, and gives 64% as an example. To say that honestly you need three numbers. If Tomas had 25 comparable chances, fired the machine in 16 and got this particular draft in 12, then it fired 64% of the time, produced this draft 48% of the time, and produced it in 75% of the firings. A person should be able to see that history, correct it and clear it. The number can be a suggestion. It is never permission.

## The fourth movement

The brief compares building social systems with building production lines, and writes it as T-(u), (T)-u and T-(U). Those variants are kept as they are until the founder settles them. In the earlier framing, U means utilitarian and T traditional, and there are four movements.

| Movement | Earlier description | In the network |
| --- | --- | --- |
| out-U | Act in an uncertain environment | A drill breaks |
| in-U | Return to your store | See what parts and hours you have |
| out-T | Exchange with someone | Argue about who should be asked |
| in-T | **Open** | Perhaps exploring alone: growing an axiom, a word, or a sense of whom you trust |

Reading in-T as personal exploration fits the current brief well. It is a suggestion, and the founder has not confirmed it.

## Steps of faith

Sketch 10 shows two earlier meetings that leave entries [aa] and [bb]. With a third person, you can use what you learned in either before it is public. If they do not take it up, you are back on the ground floor with everything you built. In the network, that is trying a private reading with one other person before asking a project to accept it.

Notebook anchors: 04, 05-A, 05c, 05d, 05e, 06, 07, 08 and 10.
