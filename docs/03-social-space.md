# 03 / How two people become neighbours

**The founder’s premise.** Defining an axiom gives a person an n-dimensional topology. Their personal_key makes an impression on social.space. Where two impressions overlap in space and time, a topic can appear. Matching is itself a social action governed by social.code. The following coordinate model is a testable interpretation of that idea.

## A point of view can have several neighbourhoods

A personal topology is the set of meaningful relations and possible moves around a person. Think of one axiom as opening a family of dimensions. “A person affected by a repair deserves a reply” might open urgency, willingness to discuss and desired balance of responsibility. “Keep an agreement private” could limit which people or groups are reachable at all.

The number of dimensions can vary by person, axiom, community and moment. It need not equal the number of axioms. A person can be near someone for a repair and far from them for a contract. Another group may represent nearness through a network of introductions or compatible roles, with no numerical distance. A group can even seek useful disagreement.

**personal_key** is the founder’s term for the pattern a person brings. In this proposal the owner keeps definitions, machine settings, local meanings and exceptions in a private ledger. A projection discloses only the part needed for a specific purpose. **social.space** is the changing collection of these permitted impressions and their relations under a version of social.code.

## The social coordinate database

| Stored object | Fields the matching service needs |
| --- | --- |
| Dimension definition | Group, version, associated axiom, allowed values, units, meaning of missing values and comparison method |
| Projection | Short-lived participant reference, group, schema, accepted release, declared axiom references, approved values, permitted topics, allowed uses, expiry |
| Availability | Start and end time, mode such as live or asynchronous, scale, invitation preferences and withdrawal state |
| Encounter | Pair of scoped references, topic ID, release ID, decision time, invitation status and reason codes |
| Permissions | Whose authorisation, scope, permitted effect, revision, valid interval and cancellation state |

A spatial coordinate here describes social relations. Physical location is unnecessary for this example. Time is an interval of availability with a versioned clock policy. For asynchronous communities, a person could leave an explicit invitation valid for a future interval. Their offline machine is never general proof that they are present.

## The path from a rule to an invitation

1. **Define.** Ari and Bea each define or consciously adopt A.reply@1. Require an explicit personal affirmation for adoption in this example. Without a defined axiom they can rehearse alone. They have no discoverable position yet.
2. **Project.** Each chooses what can participate in matching. A policy handler computes comparable fields in a named schema. Index eligible projections by group, time window and axiom. Re-evaluate the exact rule on each candidate. The index is an optimisation.
3. **Check boundaries.** Require the same authorised group or bridge, compatible rules, common permitted topic, a live interval, valid permission to be considered and no block. Missing or incomparable required dimensions yield no offer under this rule. A zero value is a real preference.
4. **Compare.** Use the accepted community algorithm. The example uses weighted distance. A future rule might prefer contrasting viewpoints or require one willing mediator.
5. **Raise the topic.** A mapped question connects the shared axiom to the current situation. A common symbol whose meanings disagree can itself become a question. Never expose a private statement as a reason the other person sees.
6. **Offer.** A possibility produces a time-limited invitation. Check permission again when both accept, then open a session and issue WE.meet with the topic. A decline, withdrawal, block, policy invalidation or expiry closes the offer. Avoid disclosing which private condition failed.
7. **Build.** Give the pair a topic and the means to build a response. There is no empty chat composer. Each controls what, if anything, leaves their machine.

## A worked encounter under R8

Ari is available from 10:00 to 10:15 UTC. Bea is available from 10:05 to 10:20 UTC. The live intersection is [10:05, 10:15). At 10:07 both allow consideration for the repair topic. Each has defined A.reply@1.

| Dimension | Ari | Bea | Weight | Contribution |
| --- | ---: | ---: | ---: | ---: |
| Urgency | .80 | .70 | .50 | .050 |
| Openness to discussion | .60 | .80 | .30 | .060 |
| Preference for equal responsibility | .50 | .40 | .20 | .020 |

The matcher sums weight × absolute difference. The distance is .130. Under R8 the maximum is .20 inclusive, so the two are near. The question is **“Who gets the first chance to fix the shared tool?”** The difference in what each thinks is fair gives them something to respond to. Nearness alone would leave the topic unspecified.

Replay exactly these inputs with a maximum of .12, as in R7. The pair never gets an invitation. Replay under R8 at 10:15 and the interval has ended. Replay with one person declining and there is no session. A change to social.code changed who could meet, even though neither person changed.

## Making the rule inspectable

Here is a proposed extension using the earlier v0 shape. The syntax is borrowed. The targets below need new, typed action handlers.

```socialcode
rule consider_pair:
  @scale ss1
  @layer public
  @group air/repair
  when space.candidate pair
  then match.consider pair "M.repair@8"

rule open_workbench:
  @scale ss1
  when WE.meet topic
  then machine.offer topic
```

The matcher checks conditions inside a single handler. Multiple v0 “when” clauses mean alternatives, so writing one clause per required permission would be wrong. The public rule requires publication and activation. WE.meet is emitted only after the two accept. An implementation should produce a decision record with the release, policy reference, topic, checks and permitted explanation. A member can challenge why a rule used seniority without receiving another person’s ledger.

A separate policy governs what happens if several pairs qualify. For instance, a group could rotate the longest-waiting eligible people first and cap repeated invitations. Test who is consistently left waiting. Do not silently add an engagement objective.

Notebook anchors include 01, 02, 04, 05-A, 05a, 06, 07 and 08.
