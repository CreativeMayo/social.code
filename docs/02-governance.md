# 02 / Who decides what the code means?

## The founding equation

```text
public_keys(sum) = social.code implementation of the accepted community axioms
```

The brief imagines a private source of meaning with public pieces distributed among people. Preserve two ideas at once. Each person has a private centre that can make an impression on social.space. A community’s effective rule is reconstructed from member contributions under rules that the community can also change.

**Proposed engineering reading.** Treat the sum as a weighted decision over authenticated statements. Axioms, social.code and personal_key in the social sense carry meaning. Ordinary signing keys have a smaller job. A member uses a private signing key to sign a particular statement. Other parties can verify the signature with that member’s public key. The key alone says nothing about agreement or trust. The sum does no arithmetic on cryptographic keys. See [NIST on public signature verification keys](https://csrc.nist.gov/glossary/term/public_key_public_signature_verification_key).

Keep private signing material with its holder. Keep the public policy and the evidence permitted for replication as data. A person can lose a device and recover a public rule from another replica without recovering anyone’s signing key. If the founder intends a literal shared secret, that is a separate, unresolved requirement.

## How a rule comes to exist

1. **Start somewhere.** A founding group deliberately makes the first axiom, language, membership criteria, amendment procedure and rule for disagreements. Members explicitly accept this initial revision, G0. Record who accepted what. No earlier community policy is assumed.
2. **Propose.** A person or group proposes a principle, a symbol or a revision. Give it a stable ID, an exact text, examples and counterexamples. A new interpretation can be proposed without changing the axiom.
3. **Discuss.** Language groups offer readings. A domain group identifies an ambiguous case. Members try the rule privately or in an agreed simulation. Capture minority readings alongside the proposed text.
4. **Publish and decide.** Publication makes a proposal visible. The currently accepted rules choose who decides, which weights apply, what counts as an objection, the deadline and how much support suffices. Separate votes for a new axiom and its operational reading are possible.
5. **Implement and test.** Agents produce code tied to the exact accepted reading. A passing vote creates a mandate to implement. Production still uses the previous tested version until the release conditions are met.
6. **Observe.** An affected person can inspect the reason for an outcome, object, propose a test and ask for a different reading. An agent can also object. Neither observation nor prediction rewrites accepted policy on its own.

## One axiom, several readings

| Record | Example |
| --- | --- |
| Axiom A.reply@1 | A person affected by a repair deserves a chance to reply. |
| English draft | Offer each affected person a turn before closing the proposal. |
| French draft | Avant de clore la proposition, offrir à chaque personne concernée la possibilité de répondre. |
| Chinese draft | 在结束提案讨论前，让每位受影响的人都有机会回应。 |
| Alternative | Wait for every person to speak before closing. |
| Counterexample | A person explicitly declines a turn. Does the group have to wait forever? |

These are sample translations. Tie each text to the same axiom ID and list its authors, language and status separately. The wording “offer” permits a person to pass. “Wait for everyone to speak” has a different test result. A language group can dispute equivalence. Pin the accepted interpretation and keep the rejected case available for review.

A second rule, M.repair, decides who can meet to discuss a repair. It imports A.reply, an eligibility rule, a coordinate schema, a proximity rule and a topic rule. A separate community can interpret the same axiom through a rotating jury. Keep both versions identifiable.

## A reproducible sum

Suppose release R7 governs the adoption of M.repair@8. R7 imports these illustrative rules.

| Rule under R7 | Meaning for this decision |
| --- | --- |
| members@3 | Freeze the eligible set, group and subject at the start. One current statement per member. |
| age@1 | The longest continuous membership gets a factor of 1.5. Others get 1. Resolve a tie by granting both the factor. |
| trusted@4 | At least two distinct eligible repair peers have endorsed this member for this subject in the frozen register. A self-endorsement never counts. |
| multiplier@2 | x = 2 for a trusted member. Others get 1. |
| tally@6 | Multiply the two factors. At least three people must vote yes or no. Yes needs at least 75% of all eligible weight. Abstentions stay in the denominator. |

| Member | Tenure | Recognised endorsers | Weight | Vote |
| --- | ---: | --- | ---: | --- |
| Rae | 8 years | none | 1.5 | yes |
| Sol | 4 years | Rae, Uma | 2 | yes |
| Uma | 1 year | Rae | 1 | no |

The total is 4.5. Support is 3.5 / 4.5 = 77.78%. Three members participated, so the proposal passes. A simple headcount would yield only 66.67%. If a different R7 had x = 1, the result would be 2.5 / 3.5 = 71.43% and the proposal would fail. Keep Uma’s objection in either result.

This is one possible meaning of “oldest.” Alternatives include age of an axiom or time holding a relevant role. Membership tenure here is a design choice. A general trust score would lose the subject, scope and expiry of the relationship.

## Which rule decides the rules?

A proposal to change x, trust, membership or voting is itself decided using the previously accepted rules. Snapshot the dependency graph before opening a decision. Pin imports to exact group, ID and revision. If two proposed rules require each other to justify their own adoption, keep the last valid release and ask for a prior rule or an explicit founding choice. Repeating social behaviours may form loops. Definition dependencies for one decision must resolve.

A ballot names the community, motion and revision, electorate snapshot, choice, member, sequence and expiry. Verify the statement and membership, reject duplicates or stale challenges, and record a receipt. A community decides whether a later valid statement replaces an earlier one before closing. The teaching example takes one final statement per member and rejects duplicates. Delegation needs subject, duration, revocation and an explicit rule against counting both delegate and principal for the same right.

## Disagreement has more than one consequence

- **“Do not apply this to me.”** Declining a meeting ends that invitation. Individual control over participation is distinct from authority to veto a community release.
- **“That is the wrong reading.”** Attach the disputed input, expected effect and proposed reading. A political route can return the question to the people. A legal route in sketch 05b gives a named jury authority over a case. The names describe the sketch.
- **“My agent refuses this implementation.”** The agent returns the rule ID, counterexample, expected and actual effects. A community may make this advisory, require a second independent reading or suspend the release. A failed runtime permission check always blocks that effect in this proposal.
- **“We have no procedure for this.”** Report the gap. A proposed fallback keeps R7 for existing safe actions and withholds the ambiguous new action. Forking, a cooling-off interval, mediation or a new founding decision are choices to settle.

A group can change its own dispute procedure. It cannot confer another group’s authority by naming it. Cross-group action needs compatible permissions or a bridge both groups have accepted. A public release should explain what changed and the permitted reasons for the result without exporting everyone’s personal ledger.

Notebook anchors include 05a, 05b and 05e. The earlier rule grammar is in sources/social-code-v0.md.
