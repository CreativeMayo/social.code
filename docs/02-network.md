# 02 / Projects that stand on each other

**Status.** The founder's direction is that axioms are set by other groups' social.code, in a network of overlapping and interlocking projects. The mechanism below is proposed. It runs in the example, with invented projects.

## What is in a project

| Part | What it holds |
| --- | --- |
| Axioms | What the project takes as given. Some are stated in place. Most are taken from another project, at an exact revision. |
| social.code | What the project has worked out: its rules, and what its words mean. |
| Members | Characters, with the standing each has earned here. |
| Agents | Who writes the code, and what this project allows them to do. |
| Public record | Every decision, every objection that was outvoted, and every release. |

Whether something is an axiom or social.code depends on where you stand. "Offer everyone affected a turn" is social.code in Right of Reply, where people argue about it. It is an axiom in Shared Tools, where people get on with mending drills.

## The example network

```mermaid
flowchart TD
  RR[Right of Reply<br/>what is a fair chance to answer?]
  WM[Who Meets<br/>who gets brought together?]
  SF[Strangers First<br/>one character's own axiom]
  PW[Plain Words<br/>does it say the same in your language?]
  ST[Shared Tools<br/>borrowing and mending]
  QF[Quick Fix<br/>a fork of Shared Tools]
  SH[Shipping Terms<br/>draft agreements]
  RR --> WM
  WM --> RR
  SF --> WM
  RR --> PW
  PW --> RR
  RR --> ST
  WM --> ST
  RR --> SH
  WM --> SH
  RR --> QF
  WM --> QF
  ST -. forked .-> QF
```

An arrow runs from the project that worked something out to the project that takes it as an axiom. Every project except Strangers First also stands on Fair Count, which works out whose yes counts. [Chapter 03](03-deciding.md) covers that one.

## What it looks like

This is the whole of Shared Tools at revision 2, apart from its comment.

```socialcode
project shared-tools revision 2

axiom counting from fair-count revision 1
axiom reply from right-of-reply revision 2
axiom matching from who-meets revision 1

means affected owner borrower

rule fix_or_replace:
  when tool.breaks tool
  then decision.open tool
  then turn.wait 48
```

The rule grammar is Social Code v0 from the earlier notes ([sources/social-code-v0.md](../sources/social-code-v0.md)). Three kinds of line are proposed additions.

| Line | Read aloud |
| --- | --- |
| `project shared-tools revision 2` | This is Shared Tools, second revision. |
| `axiom reply from right-of-reply revision 2` | On replying, we take what Right of Reply had settled at its second revision. |
| `means affected owner borrower` | When we say affected, we mean the owner and whoever had it on loan. |

An axiom can also be stated in place, with its words in quotes. A fork says so in its first line: `project quick-fix revision 1 from shared-tools revision 1`.

A line of social.code should always survive being read aloud. If the person it affects cannot follow it, it is not finished.

## How standing on something works

**Only published rules travel.** A rule marked `@layer public` comes along when another project takes the axiom. Everything else stays home.

**One rule sets off another.** When a tool breaks, Shared Tools opens a decision. Right of Reply's rule says that opening a decision means offering a turn. Neither project had to know about the other's agents. The interaction is made of steps from several projects, and each step names the one that asked for it.

**The same name means your own reading.** Shipping Terms writes its own `offer_turn`, with a formal notice and ten days of silence counted as a pass. That replaces the rule it would have inherited. If two axioms bring in the same rule, the project has to write its own reading before any code is released.

**Words stay put.** Who Meets says that `affected` means the person who objected. Right of Reply stands on Who Meets, and that must not quietly change who Right of Reply thinks is affected. A word means what the project that wrote the rule says it means. If that project left it open, the project using the rule decides. To borrow a word, say so: `means stranger from strangers`.

**The link names an exact revision.** Nothing changes under your feet.

## Projects can go in circles

Right of Reply stands on Who Meets, and Who Meets stands on Right of Reply. That sounds impossible and is not, because the revisions take turns.

```text
Right of Reply   r1 ──→ r2 ──────────────→ r3 ──→ r4
                  │      ↑                  │      ↑
Who Meets         └→ r1 ─┘                  └→ r2 ─┘
```

A revision can only stand on revisions that were already accepted. So the projects circle, the revisions never do, and any decision can be traced back to a beginning. The circle is what lets people change the conditions they meet under.

## How a change travels

This is the story `python3 example/story.py` tells.

1. **Two agents disagree about a word.** A drill breaks at Shared Tools. One agent reads "affected" as the owner. The other reads it as the owner and the borrowers. No code is released and nobody is contacted. The word becomes a topic.
2. **People settle it.** Revision 2 says owner and borrower. An agent writes the code, another checks it, and it runs.
3. **Some leave.** Fern thinks the owner alone should answer. Quick Fix forks from Shared Tools and runs that way. Both readings are now live.
4. **An objection goes to its source.** Ines, who reads French, is offered a turn in English. The agent followed its rule, and the rule came from Right of Reply, so the objection goes there. Right of Reply accepts revision 3, which adds "in a language they can use".
5. **Each project decides for itself.** Five projects stand on the older revision. They can take the new one, stay, or fork. Shipping Terms stays, and its reason is public.
6. **The change comes back round.** Who Meets takes the new revision. It also takes an axiom that one character had been growing alone, that strangers should meet more often than friends. Right of Reply then stands on the new Who Meets. The next time it argues about itself, six people are asked instead of three.

## Taking, staying, forking

| Choice | What it means | What stays true |
| --- | --- | --- |
| Take | Stand on the new revision | The project's own members decide, by their own rules |
| Stay | Keep the old revision, and say why | The page shows that a newer one exists |
| Fork | Start a separate project from here | The original is untouched. The fork names its origin and asks people to join afresh |
| Object | Bring a case to the project whose rule caused it | It is recorded, even if it is outvoted |

An update is never pushed onto a project that did not choose it. That has a cost. People can go on living under a reading everyone else has dropped, so the page has to make that easy to see.

## Limits to notice

A popular axiom gives the people who tend it a lot of quiet power. Showing who stands on what is a start. [Chapter 03](03-deciding.md) asks whether those who depend on an axiom should have a say in it.

A new axiom can also ask agents to do something the project never agreed to. The project's list of allowed actions sits outside its social.code, so nothing it takes from elsewhere can widen it. [Chapter 04](04-agents.md) has the details.

Notebook anchors: 05-A (combine axioms), 05-B (a system aware of itself) and 05a (constellations and networks).
