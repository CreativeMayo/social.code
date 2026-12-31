# 07 / What works, and what to build next

## What runs today

There are two things. [The app](../app/README.md) is the real one: signed records, machines that swap copies, a workshop, and AI agents that write the code. [Chapter 08](08-friends.md) says what happened when it was used. The example below is smaller and always gives the same answer, which makes it good for reading.

```sh
python3 example/story.py
python3 -m unittest discover -s example -v
```

Python 3.10 or later, with nothing to install.

| File | What it does |
| --- | --- |
| [example/projects](../example/projects) | Nine invented projects. Each has its social.code, one file per revision, and its members, votes and agents. |
| [example/social_code.py](../example/social_code.py) | Reads social.code. It also reads every example in the earlier notes. |
| [example/agents.py](../example/agents.py) | Writes Python from social.code, compares two agents' versions, and runs the result inside limits. |
| [example/network.py](../example/network.py) | Follows axioms, counts votes, finds who stands on what, and works out who meets. |
| [example/story.py](../example/story.py) | Tells one change from start to finish. With `publish`, it refreshes the public record. |
| [example/public](../example/public/README.md) | What the agents wrote, in public. |

It really does parse the social.code, write code from it, stop when two agents differ and run what is released. The people, votes and counts are invented. The agents are simple programs that always give the same answer, with one or two readings written in for them. In the example no AI model is involved, nothing is deployed, signatures are not checked, and nobody is contacted.

## Try changing it

| Change | What you should see |
| --- | --- |
| In `shared-tools/r3.social.code`, make it `means affected owner` | The new release waits, because a case says Ines and Tomas would be missed. Revision 2 keeps running. |
| In `shared-tools/project.json`, remove `notice.translate` from `allow` | The new release waits, because the axiom asks for something the project does not allow. Revision 2 keeps running. |
| In `right-of-reply/project.json`, turn Sol's yes on revision 3 into a no | The story stops and says its members did not accept it. |
| In `network.json`, remove `open_to_strangers` from Gil | Gil is no longer asked to discuss Right of Reply. |
| In `offer-a-repair/r1.social.code`, set `signal.gate` to 0.7 | The machine stays quiet. |

After a change to the social.code, run `python3 example/story.py publish` so that the agents write their code again. The tests describe the original files, so some will fail until you change them back.

## In what order

The app has a first version of 1, 3 and 4, and part of 5. Step 2 is the one most worth doing next.

1. **A registry people can walk around in.** Open a project, see what it stands on and who stands on it, read its social.code aloud, and follow any step back to its source. Reading only, from the files that exist.
2. **What would change.** Edit a reading and see what every project that stands on it would do differently, before anyone decides. This is where the network becomes useful to think with.
3. **A place to explore alone.** Start a project of one from an axiom, try it on invented situations, hear the result, change it and keep every revision. It has to be good enough to come back to with nobody else there.
4. **AI agents, watched closely.** Let two real agents write code from the same social.code. Measure how often they differ, and whether they notice an open word. Synthetic situations only.
5. **Meeting over a topic.** Two people, one axiom, two readings. They build an answer without an empty chat box, and can turn it into a proposal.
6. **Real projects.** This repository could be the first. Its axioms are in [chapter 00](00-founder.md), its agents already write the code, and it has decisions waiting. Start with a few people who know each other and a project where a mistake is cheap.

## Choices still open

| Question | Working answer | Where |
| --- | --- | --- |
| Does each axiom get its own character? | A character can hold several | [05](05-people.md) |
| Should projects that stand on an axiom have a vote on it? | They can object, stay or fork | [03](03-deciding.md) |
| Can one person's characters all vote in one project? | They can speak. Weight is earned there | [03](03-deciding.md) |
| What happens when two projects both have a rule? | Agents do only what both allow | [03](03-deciding.md) |
| May agents use judgement about a word? | Only if the project says so in public | [04](04-agents.md) |
| How does blocking someone work across characters? | Not solved | [05](05-people.md) |
| Who hears a dispute? | Whoever a project's own social.code calls | [08](08-friends.md) |
| What is in-T, the fourth movement? | Perhaps personal exploration | [05](05-people.md) |
| Which spelling of T/U is right? | Kept as written until the founder says | [05](05-people.md) |

## A test for any new rule

Give one short situation where it changes what happens and one where it must not. Add the edge case and a refusal. Say which axiom it comes from, who else stands on it, and where someone would go to object.
