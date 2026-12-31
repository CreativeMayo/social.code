---
tags: [vision, ledger]
updated: 2026-12-12
---
# Ledgers: air, conscious, unconscious

Everyone has a **private ledger**. The community shares one **lore chain**. Between them sits an **exchange**, where private rules meet other people.

## The iceberg (one person's ledger)

| Layer | Who can see it | What is in it | How things arrive |
| --- | --- | --- | --- |
| **Air** (public) | Anyone | Social code you have published, under public group labels | You say "publish" on a conscious rule |
| **Conscious** (private, shareable) | You, and whoever you share it with in person, in a debate or an exchange | Community rules you have discovered and responded to, plus social code you wrote yourself | **Discovery** through social code (forced or optional), or you make a rule yourself and say "I accept" |
| **Unconscious** (private) | Only you, and only if you look | The community's rules that apply to you but you have never looked at (never discovered, never discussed) | Inherited: joining a community gives you its current lore as defaults |

Most of the iceberg is under water. That is deliberate: you are governed by far more rules than you have ever examined. The game is to surface them, one discovery at a time.

### Moves between layers
```mermaid
flowchart LR
  U[Unconscious<br/>inherited rule] -- "discovery<br/>via social code" --> C[Conscious<br/>examined rule]
  W[Your own words] -- "I accept" --> C
  C -- "publish + group label" --> A[Air<br/>public rule]
  A -- "adopted in a lore block" --> L[(Lore chain)]
  C -- "retract" --> R[Retracted<br/>history kept]
  A -- "retract" --> R
```

- **Discovery** lifts an unconscious rule into consciousness, and it is always mediated by social code. It comes in two kinds:
  - *Forced*: the situation puts the rule in front of you. Two people meet, and the topic they have to talk about is a rule that is unconscious to one or both of them. The social code of the meeting raises it.
  - *Optional*: the line offers it ("There's a rule you've lived by but never looked at. Want to hear it?") and you choose.
  Once you respond to a discovered rule (agree, object, ask about it), it sits in your conscious layer. In the ledger that response is stored as a `comment` entry pointing at the rule; agreeing counts as a response, because what matters is that you looked.
- **Publish** moves a conscious rule into the air (below). Discovery never publishes anything; publishing is always your own move.
- **Publish** is like turning a GitHub repository public. Only conscious rules can be published, so nobody publishes something they have not examined.
- **Retract** never deletes. The ledger is append-only; a retraction is a new entry pointing at the old one. You can change your mind; you cannot rewrite the past.

## The air is grouped, and the groups are labelled
Public rules live under group labels, the way HTML has `<header>`, `<section>` and `<h1>`...`<h6>`. A label is a path: `air/sport/football`, `air/in-person/we`. The labels themselves are public, so anyone can see how the air is divided before they read a word of it. See [[Social Code v0#Groups]].

## The lore chain (the shared block)
Bitcoin's useful idea, without the money: everyone agrees on the most recent block. Here a block is a small list of published rules the community has adopted as *lore*, plus the hash of the previous block.

- **No mining, no coins.** Adoption is a vote, through the conflict-resolution routes in sketch 05b: a people's vote, or a jury vote for disputes.
- **Cadence.** One block a week to start ("lore Sunday"). Freezing on a schedule worked for One Million Checkboxes; see [[One Million Checkboxes - scaling and costs]].
- **Tiny.** A block is a few hashes and a timestamp, so it can be cached at the edge and read by millions at almost no cost; see [[Lessons for the ledger]].
- **Inheritance.** Adopted lore becomes the default unconscious layer for new members of that community.
- **Genesis.** The first block comes from founding sessions: the founder and friends having intentional interactions to set up the groups, rules and sequences ([[Steps of Faith#The ground floor was built on purpose]]).

## The exchange (between private and public)
Rules meet other rules before they meet the public. The exchange runs at social scales ss1 to ss3: you and one person, a mediated three-way, a small group. This is where the operations in [[Axioms]] happen: compare, sort, group, sequence, vote. It is also where most forced discovery happens: meeting someone is the fastest way to find the rules you never noticed you keep. An exchange can end in:
- an agreement (both parties write the same rule to their conscious layers, each with a `ref` to the other's entry);
- a proposal to the air (one party publishes, the other endorses);
- a **step of faith**: you run a conscious rule from an earlier exchange (ledger [aa], [bb] or both) with someone new, before it is public ([[Steps of Faith]]);
- nothing, which is fine.

## Entry format (v0)
Each ledger entry is one line of JSON, hashed and chained to the previous one:

| Field | Meaning |
| --- | --- |
| `seq` | 0, 1, 2... in this ledger |
| `author` | The owner's E.164 number, or `community` for inherited rules |
| `layer` | `unconscious`, `conscious` or `public` |
| `kind` | `rule`, `comment`, `lore`, `note`, `publish`, `retract` |
| `text` | The rule in social code, or plain words |
| `groups` | Group labels (public entries) |
| `ref` | Hash of the entry this one refers to |
| `ts` | ISO timestamp |
| `prev` | Hash of the previous entry |
| `hash` | SHA-256 of all the above, canonical JSON |

Your private ledger can always be exported as one markdown file (`private.ledger.md`) with the three layers as headings. "The solution is built on my private.ledger.md, I can upload it if you just give me permissions." (Handover)

## Open questions
- Who can see a conscious rule you shared in person? Proposed: the people present, recorded as a share entry, revocable.
- Can a community fork its lore? Probably yes, with the fork visible as a labelled branch.
- What does the fourth stage (in-T) of the [[Axioms]] loop look like in ledger terms?
