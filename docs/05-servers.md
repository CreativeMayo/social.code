# 05 / What lives on the servers and what travels with a person

**Proposed deployment.** The system below describes how the project could run. This repository contains design material and a local simulation. There is no live registry, matching service, autonomous agent fleet or deployed store of user records.

## A public rule has three lives

1. **Meaning.** A community registry stores versioned axioms, texts in different languages, social.code sources, imports, tests, proposals, decisions, dissent and the shared lore history.
2. **Execution.** An agent workspace reads an accepted revision. It generates and maintains the implementation, tests it against the community examples and packages a release. Production serves one named, tested version per community and purpose.
3. **Replication.** A member’s client stores the current accepted public material and evidence it is allowed to hold, plus the member’s personal position. A community can still inspect its rules and prior decisions while disconnected.

```text
member device                         community servers
─────────────                         ─────────────────
private ledger ── permitted parts ──→ projection store → matcher
machine editor ── bounded grant ────→ event queue → runner → private inbox
proposal ───────────────────────────→ discussion → decision → registry
cached release ←── manifest + diff ── release store ← tests ← agent build
personal receipt ←─────────────────── decision and execution history
```

## Concrete storage plan

| Object | Authoritative online copy | Member redundancy and boundaries |
| --- | --- | --- |
| Axiom, reading, dependency | Versioned registry and immutable content store | Cache complete adopted texts, language variants and pinned dependencies for joined groups. |
| Decision | Membership snapshot, policy, evidence, totals, objections and review outcome in a restricted database | Cache public decision and permitted evidence plus one’s own receipt. A private ballot requires an agreed audit process. |
| Release | Manifest, source revision, agent description, tests, executable identifier and previous release in artifact storage | Verify release identity, keep current and previous manifests, public rules and test cases. Optionally keep the runnable evaluator. |
| Personal ledger | Owner’s client is primary for private notes. Optional protected backup in the owner’s account. | Keep self-defined axioms, meanings, grants and machines on the owner’s devices. Other members never receive this material by default. |
| Social coordinates | Short-lived projection store and time index | Owner can inspect and withdraw their own projection. Other users receive only agreed encounter details. |
| Machine and runs | Versioned opt-in execution copy, restricted event queue, run journal and drafts | Synchronise the owner’s designs, versions and receipts. Keep unarmed designs local. |
| Learning history | Optional scoped observations with expiry | Keep personal counts and correction controls. Do not copy intimate histories to every member. |

One starting implementation could use a relational database for decisions, grants, projections and unique event IDs, object storage for releases, and a queue for run requests. One process can host the first version if those access boundaries are preserved. Keep authoring agents separate from the production executor. A code-generating agent needs access to a test fixture, not everyone’s private data.

### What exactly can a member reconstruct?

For public voting, a replica with the prior rules, frozen eligibility and trust facts, authorised signed statements and proposal can replay the weighted decision. If ballots are private, a person may only be able to check their receipt and the published totals. State that limitation in the manifest and assign a review process. Public keys alone cannot recover lost text, evidence or private state.

Every joined device should be offered the accepted public bundle and its required history or an agreed checkpoint. A minimal client can retain a checkpoint and fetch older versions on demand. A voice-only user may choose an independent export or a second custodian. A server-side account on the same failed machine is insufficient redundancy.

## From accepted text to running code

Suppose R7 admitted pairs at distance ≤ .12. Members adopt M.repair@8, which allows ≤ .20. A release manifest might contain the following fields. These are illustrative identifiers.

```json
{
  "group": "air/repair",
  "release": "R8",
  "previous": "R7",
  "axioms": ["A.reply@1"],
  "reading": "M.repair@8",
  "adopted_by": "decision-42",
  "decision_policy": ["members@3", "age@1", "trusted@4", "multiplier@2", "tally@6"],
  "projection": "repair-coordinates@1",
  "test_suite": "repair-cases@8",
  "implementation": "matcher-python@8",
  "effect_limit": "invite-only"
}
```

An actual manifest would also pin content digests, signing identities, expiry and activation time. Keep decisions and deployments as different events.

| Stage | Agent responsibility | Evidence a member can inspect |
| --- | --- | --- |
| Interpret | Read pinned texts and imports. Identify ambiguous claims. | Rule-by-rule reading and counterexamples |
| Generate | Write or update the Python or Rust handlers, database query and migration. | Source diff tied to the accepted change |
| Check | Run conformance tests, compare old and new outcomes on synthetic cases and check permission boundaries. | A .13 pair changes, a blocked pair never does |
| Challenge | A second reading can flag a discrepancy, such as using < instead of ≤. | Failing boundary case and the community’s dispute route |
| Stage | Run without external effects. Compare counts of new, lost and repeated matches. | Impact report and activation conditions |
| Activate | Advance the active reference only if its parent is still current and release checks pass. | Exact release, activation receipt and previous version |
| Maintain | Watch errors, investigate objections, revert faulty code and propose revisions. | Incident, affected decisions and replayable cases |

Agents own the implementation work. The accepted policy determines which agents may release, when competing readings require review and how to halt a bad roll-out. An agent’s permission to write a matcher does not imply permission to change the vote that authorised it. Agent selection, tests and review rules are themselves candidates for social.code changes under a prior revision.

A community can accept code A and dispute code B even when they cite the same sentence. Require agreement on observable outcomes. A Rust implementation should take the same fixture as the Python one and produce the same reason codes, including at the boundary. Define integer units or decimal rounding, ordering, clocks, null handling and tie breaks as part of the contract.

## Failure and recovery

- **Disconnect.** The owner keeps building and rehearsing with the cached release. Display its age. Queue a proposal with its parent revision. A stale copy cannot authorise a fresh outward effect.
- **Reconnect.** Obtain the latest accepted manifest and missing history from the server or an authorised peer. Verify the lineage from a known release. Reconcile local changes by stable IDs. If a parent changed, offer a replay or a new proposal. Never silently reinterpret a recorded decision.
- **Divergence.** If peers provide incompatible successors, keep the last agreed state, pause contested actions and invoke the group’s dispute process. A deliberate fork gets a new identity and an explicit choice to join.
- **Server loss.** Retain independent backups of the registry, restricted decision evidence and permitted owner backups. Restore to a clean environment, replay releases, compare with member-held manifests and test the active version before resuming. Member copies alone may lack private ballots or histories.
- **Lost device.** Revoke that signing identity and its sessions, use the previously chosen recovery procedure, register the replacement and recover permitted data. Without an owner backup, private machine state can be lost. Other people’s public keys cannot restore it.
- **Faulty rollout.** Pause effects. Move service to the last compatible safe implementation or halt the affected feature. Preserve adoption history. A technical rollback cannot silently repeal an axiom. If R7 is no longer authorised, an R8 repair must pass checks before resuming.
- **Privacy and withdrawal.** Keep public version history separate from erasable private content. Expire projections and events, purge withdrawn grants, minimise retained receipts and record the time when backup copies age out. A public copy another person has saved cannot reliably be recalled.

Before a live pilot, decide who holds recovery authority, what must be public, who may audit ballots, how long each class of data survives and what to do when a person cannot be reached. Test restoration, cancellation during a run, contention between releases and refusal by an agent. The simulation makes no security or availability guarantee.
