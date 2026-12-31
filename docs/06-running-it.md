# 06 / Where everything lives

**Status.** Proposed, and not deployed. [The app](../app/README.md) runs a first version of it on one computer or a local network. The example keeps everything in local files and contacts nothing.

## Three places

```text
a person's devices                      public                              project agents
──────────────────                      ──────                              ──────────────
private ledger                          registry of projects                read accepted social.code
characters and signing keys   ───────→  axioms, social.code, decisions ───→ write code and compare
unpublished projects           publish  who stands on whom                          │
machines, armed or not                  public record of releases  ←────────────────┘
        ↑                                       │                             run interactions
        └──────── offers, topics, receipts ─────┴─────────────────────────────→ inside limits
```

| What | Main copy | Who can see it |
| --- | --- | --- |
| Axioms, social.code, revisions, forks | Public registry | Anyone |
| Who stands on whom | Public registry, worked out from the links | Anyone. A link from a private project is not shown. |
| Decisions and dissent | Public registry | Anyone, unless the project uses secret ballots |
| Code, comparisons, releases | Public record | Anyone |
| Projects not yet published | The person's own devices | That person |
| Which characters are the same person | The person's own devices | That person |
| Signing keys | The person's own devices | Nobody else |
| What happened in an interaction | The project running it, for a limited time | The people in it, and a public count at most |
| Armed machines | A limited copy with the person's own agent | That person |

Git already does much of this well. Plain text, exact revisions, history, forks and many copies are what a registry needs. It would be sensible to start there and add the parts Git does not have: axiom links that can be followed both ways, weighted decisions, characters, and agents that act.

## What the registry has to answer

1. What does this revision stand on, all the way down?
2. Who stands on this, and on which revision?
3. Which rule, in which project, caused this step?
4. If this changes, what would other projects' agents do differently?
5. Who decided this, under which counting rule, and who disagreed?

The first, second, third and fifth are answered in the example. The fourth is the most useful thing to build next.

## A release

A release ties one accepted revision to one piece of code. Deciding and releasing are separate events. People can accept a revision that then waits, because two agents disagree or a case fails. While it waits, the last released version keeps running. If there is none, as with Shared Tools r1, nothing runs.

A release records the project and revision, the exact revisions it stands on, the agent that wrote it, the agents that compared it, how open words were read, the cases it passed, what the agents are allowed to do, and the version to go back to.

When a project takes a new revision of an axiom, it goes through all of this again. An upstream release never starts a downstream one.

## When something breaks

- **A server is lost.** Every member's device can keep the public material for the projects they are in, and what those stand on. That is enough to rebuild the registry. It is not enough to rebuild anyone's private work, which needs its own backup.
- **A person is offline.** They can go on exploring with the last copy they have, which shows its age. A proposal made offline says which revision it started from.
- **Two copies disagree.** Keep the last revision both have. Hold any action that depends on the difference, and ask the project.
- **A device is lost.** Retire that signing key and use the recovery method the person chose earlier. Each character needs this separately, or recovering one would reveal the others.
- **A release does harm.** Stop the actions first, then go back to the last good release. Going back undoes the code. It does not undo the decision, which people can revisit.
- **An axiom goes bad upstream.** A project can stay on the revision it has, or fork the axiom. If a revision is unsafe, its own project should be able to mark it, and every project standing on it should see that.
- **A project is abandoned.** Its last revision stays readable. Anyone standing on it can fork it. Whether others may take over the name is a question for its own rules.

## Privacy

Public here means the rules, the decisions and the agents' work. It does not mean the conversations. Keep what people say to each other out of the record by default, let private things expire, and keep them apart from the history that is meant to last. Something published and copied cannot be called back, and people should be told that before they publish.

Signing keys only show that a statement came from a character. See [NIST on public signature verification keys](https://csrc.nist.gov/glossary/term/public_key_public_signature_verification_key). They say nothing about whether the statement is wise.

## Before anyone real uses it

Settle who can recover a character, what a project may never be allowed to do whatever it votes for, how long an interaction is kept, how someone outside every project can raise a harm, and who answers when an agent gets it wrong. The example makes no promise about security.
