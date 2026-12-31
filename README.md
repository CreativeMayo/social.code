# social.code

**Two people are online. Who decided they could meet?**

The people affected by a matching rule can inspect it, disagree with it and make a different one together. A meeting opens a shared question. Each person builds a reusable way to respond. They can keep it private, bring it into another encounter or give it limited permission to work while they are away.

**Axioms → social.code → fully agent-managed code → social experience → new proposals**

Axioms say what matters. A community’s social.code states how those principles apply. Its agents write and maintain the executable rules in languages such as Python or Rust. Which agents get to interpret a rule, how to resolve their disagreements, and even who meets to discuss it can be governed by other social.code.

## Start from a phone

[Download the whole repository as a ZIP](https://github.com/CreativeMayo/social.code/archive/refs/heads/main.zip) or [read the short setup guide](START-HERE.txt).

For a Claude Project, add [SOCIAL-CODE.txt](SOCIAL-CODE.txt) and [SKETCHBOOK.pdf](SKETCHBOOK.pdf) to project knowledge. Paste [CLAUDE.md](CLAUDE.md) into project instructions. The text gathers the brief, architecture, example, photo labels and selected earlier notes. The PDF has a linked index and all 18 notebook photographs. There is no need to upload every file separately.

## Read the architecture

Begin with [the founder’s words](docs/00-founder.md) for the original language behind the design.

| Start with a question | Chapter |
| --- | --- |
| What kind of social experience are we building? | [01 · Founder’s direction and the T/U loop](docs/01-intent.md) |
| What does public_keys(sum) mean? | [02 · Axioms, language groups, weighted decisions and dissent](docs/02-governance.md) |
| How can a rule make two people neighbours? | [03 · Personal topology, time and the coordinate database](docs/03-social-space.md) |
| How can someone build a narrative without a chat box? | [04 · Signals, reusable machines and offline authority](docs/04-machines.md) |
| What lives online and what can a member recover? | [05 · Replicas, agent-managed releases and server recovery](docs/05-servers.md) |
| What would a first prototype have to prove? | [06 · Cloud experiments and open choices](docs/06-build.md) |

Read the [original photo labels and captions](photos/README.md) or go back to the [earlier WorthyWinners material](sources/README.md). Historical notes preserve earlier approaches. The chapters explain what is proposed now. A single set of sample numbers shows the consequences of changing one rule.

## Run one encounter

Use a Python 3.10+ environment, including a Claude Code cloud session with this repository selected.

```sh
python3 example/encounter.py
python3 -m unittest discover -s example -v
```

Ari and Bea are .13 apart. Under R7 the limit is .12. A weighted decision changes it to .20 under R8. They now have the option to meet. Inspect [the inputs](example/repair.json), [the Python example](example/encounter.py) and [the tests](example/test_encounter.py). The case also replays an offline draft and distinguishes a 64% observed firing rate from authorisation.

This is an architecture and a local simulation with fictional people. The proposed servers, autonomous coding agents and live social network have yet to be built. There is no external service to configure for the example.
