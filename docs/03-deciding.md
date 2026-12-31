# 03 / Whose yes counts

**Status.** The equation is the founder's. The reading of it, the numbers and the procedure are proposed. The counting runs in the example.

## The founding equation

```text
public_keys(sum) = social.code implementation of the accepted community axioms
```

Many people each hold a private centre and give something public. Added up under a rule they share, those public pieces become the community's working code.

We read the sum as weighted acceptance over authenticated contributions. Each contribution is a statement signed by a character. The project's own counting rule says how much it weighs. The sum does no arithmetic on cryptographic keys. If a literal shared secret was meant, that is a separate requirement and still open.

Keep four things apart, because the word "key" invites mixing them up.

| Term | What it is |
| --- | --- |
| personal_key | The founder's word for the pattern a person brings. It is a metaphor. |
| Signing key | A small technical thing that shows a statement came from a given character. |
| Private ledger | What a person has worked out, and keeps. |
| Replica | A copy of public material, so that no single server can lose it. |

## The sum is taken inside one project

In a network there is a temptation to add everything up. Don't. Each project takes its own sum, over its own members, about its own revision. That sum also decides which axioms the project stands on. Nobody votes on "the network".

## A sum you can check by hand

Right of Reply is deciding on revision 3. The rule comes from Fair Count.

```socialcode
rule count_acceptance:
  @layer public
  when reading.proposed
  then weight.longest 1.5
  then weight.trusted 2
  then weight.newcomer 0
  then accept.quorum 3
  then accept.share 0.75
```

Read aloud: when a reading is proposed, the longest-standing member counts one and a half times. Someone two other members have vouched for counts double. A newcomer nobody has vouched for speaks but does not count. At least three must vote, and three quarters of all the weight must say yes.

| Member | Here for | Vouched for by | Weight | Vote |
| --- | ---: | --- | ---: | --- |
| Rae | 8 years | nobody | 1.5 | yes |
| Sol | 4 years | Rae, Uma | 2 | yes |
| Uma | 1 year | Rae | 1 | no |

That makes 3.5 of 4.5, or 77.8%, and the revision is accepted. If being trusted counted for nothing extra, it would be 2.5 of 3.5, or 71.4%, and it would fail. Not voting counts against, because the total includes everyone's weight.

Uma's no is kept with the reason: "Nobody has said who does the translating." The vote was lost and the question is still good.

## The counting rule is somebody's axiom too

Fair Count is a project like any other. People there argue about whether long membership should count for more. Others take its rule as an axiom, or write their own. Strangers First has one member and needs only that member's yes.

A rule about deciding is changed under the version that came before it. Otherwise a group could vote itself a new way of counting and use it on that very vote. The first revision has nothing before it, so every founder has to agree.

A project can trap itself. Two people who take a rule that needs three votes can never change anything again. The example checks for that before it accepts a revision.

## Four kinds of no

**"Not me."** Anyone can decline a meeting or leave an interaction. The others learn that it closed and nothing about why. This needs no vote and no reason.

**"That is not what it means."** An objection names a case, what happened and what should have happened. It goes to the project whose rule caused the step. Sketch 05b draws two routes from there. In the political one, the people vote on the general rule. In the legal one, a small jury settles this case.

**"I won't build that."** An agent can refuse too. It returns the rule, the case and what it thinks would happen. A project decides whether that is advice, needs a second agent or stops the release. In the example, two agents who read a word differently always stop it.

**"We never said."** Sometimes there is no rule. The agent reports the gap and holds back. A gap is an invitation to write social.code, and most of a young project's rules will start that way.

## When people cannot agree

They can fork, and mean it. On GitHub a fork is often a formality. Here it splits a group of people, so the page should show both readings fairly and the original should not lose anything it had.

Before that, the matching axiom matters most. Under Who Meets r1, only Right of Reply's own members discussed the language problem. Ines, who raised it, was not asked. Under r2 she is, and so are two people with no tie to the group. Who gets to be in the room is itself a rule, and it is somebody's project to improve it.

## When two projects both have a rule

Ines borrows a drill at Shared Tools that is owned by a member of Quick Fix. Both have a rule about who answers when it breaks.

**Proposed.** The agent does only what both allow, and reports the clash as a topic for both projects. A shared axiom settles it if there is one. A project cannot gain authority over another one's members by naming them. The example does not cover this yet.

## Questions for the founder and the communities

| Question | Working answer | What another answer would change |
| --- | --- | --- |
| Do projects that stand on an axiom get a vote on it? | No. They can object, bring cases, stay or fork. | A vote would protect them, and would let a crowd take over a small project. |
| Can one person's characters all vote in one project? | They can all speak. Weight has to be earned from other members there. | Nobody can detect two characters who vouch for each other. A stricter answer means someone has to know who is who. |
| Who or what is "oldest"? | The longest-standing member. | Counting the age of a rule would reward ideas that last. |
| What does a public vote reveal? | Who voted, how, and any reason given. | A secret ballot protects people and makes the sum harder to check. |

Notebook anchors: 01, 02, 05b and 05e.
