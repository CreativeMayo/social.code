# 06 / What to build first

## The first complete experience

A person alone can define an axiom, create a symbol, arrange a machine and listen to a result. A second person changes what is possible. Together they can inspect the reason for the encounter, produce different narratives, reach no agreement and still leave with something usable. They can challenge the meeting rule using the same medium.

The supplied Python example is a deterministic model of parts of that experience. It consumes a completed decision fixture. It does not interpret arbitrary natural language, parse v0, train a model, persist secrets, authenticate a ballot, run a live agent or offer a user interface.

## First cloud session

Run these commands from the repository root with Python 3.10 or later. No third-party packages are needed.

```sh
python3 example/encounter.py
python3 -m unittest discover -s example -v
```

Look for R8, a distance of 0.1300, a meeting about the shared tool, a private draft, a quiet result ten minutes later and three observed rates. Decimal values in the trace are printed as strings. Clock values are minutes from midnight UTC on the example day. The offline exercise is a replay of a separate authorised workshop event. It does not assume the meeting is still open.

Copy the fixture to experiment, or edit and revert it in a branch. The tests expect the original fixture.

| Change in example/repair.json | Expected effect |
| --- | --- |
| Change policy.trust_multiplier to "1" | Adoption fails. R7 remains active. |
| Set proposed.dispute_hold to true | Adoption succeeds. Activation waits. |
| Set proposed.radius to "0.13" | The pair still qualifies on the boundary. |
| Set people[1].accept to false | No shared topic or live rehearsal. The independent workshop grant remains separate. |
| Set machine.aim to "axiom" | Rehearse a proposal that offers everyone a turn. In production, edits create a new revision that must be rearmed. |
| Set grant.revoked to true | Offline work stops, and the live rehearsal remains possible. |

## Ordered experiments

1. **Build the solo instrument.** One touch or voice input per turn. Show the connection, gain, time, gate, terms and output. Let the owner preview, save, reopen, duplicate and pause a machine. Compare two attempts without another person online. No free-text chat composer.
2. **Add a second simulated participant.** Show only the reason both permitted. Accept or pass on each side. Let one person change their projection. Let either withdraw during the invitation. Demonstrate a missed step without deleting prior work.
3. **Make the rule editable.** Read a proposed change back in plain language. Preserve the exact revision and alternative reading. Let sample members decide using the current policy. Let an agent raise the equality counterexample. Compare release outcomes before activation.
4. **Persist and recover.** Store two simulated owner ledgers separately. Pin releases, sync allowed parts to replicas and resume after a disconnect. Prove a stale copy cannot authorise an effect. Exercise an interrupted write and a restore from a clean database.
5. **Add limited offline execution.** Use a queue, an atomic unique run record, revocation checks inside the committing transaction and a review inbox. Test concurrent retries, a trigger loop, expired consent and a policy update while a draft is pending.
6. **Only then connect real services.** Assign the people responsible for recovery, review and incident response. Review data retention, access, abuse reporting, account recovery and sandbox boundaries before recruiting participants. Keep production credentials and private ledgers outside the public repository.

## Decisions for the founder and communities

| Question | Current experiment | What a different answer changes |
| --- | --- | --- |
| What counts as defining an axiom? | Explicitly affirm a new or inherited one. | Requiring original wording changes onboarding and eligibility. |
| How does an axiom create dimensions? | A versioned schema projects permitted values. | A graph of roles changes both queries and explanations. |
| Why are two people near? | Shared principle, compatible time and proximity. | Productive disagreement may require a minimum difference too. |
| Which person or rule is oldest? | Longest continuous membership in the group. | Age of a rule rewards continuity of ideas instead. |
| Who defines trust? | Eligible peers endorse within a subject. | A jury or delegation model changes the authority behind the vote. |
| What does refusal block? | A person can stop their encounter. A disputed build can be held. | A veto, abstention and fork require different remedies. |
| What is the fourth movement, in-T? | Try saving a personal response. | Memory, dreams, trust and private language remain live alternatives. |
| What can a sleeping machine do? | Save a private draft when armed. | Sending, voting and committing need separate authority and failure handling. |
| Who may see the evidence? | Public rules plus scoped receipts. | Private ballots restrict independent replay. |
| How do groups share a language? | Each reading cites an axiom ID and cases. | Disputed translations may require separate branches or a bridge. |

## A useful test for every new rule

Give one short scene where the new interpretation changes an outcome, one where it must leave the outcome alone, one boundary case and one refusal. Record who proposed it, which revision decided it, what the agent changed and how the people affected can see and challenge the result.
