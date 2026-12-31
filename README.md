# social.code

**GitHub for social systems. People shape the rules. Agents write the code in public.**

People gather in projects around the things they hold to be true, and work out together what those things mean in practice. That working-out is called social.code. Agents turn it into software, in the open, and use it to run the project's online social interactions.

What one project works out, another can stand on. A group that has spent years on what a fair reply is becomes the starting point for a tool library, a shipping agreement and a rule about who gets introduced to whom. The projects overlap and interlock, and a change in one can alter the conditions the others work under.

```text
   explore alone ──┐
                   ├─→ social.code ─→ agents write the code ─→ agents run the interactions
   meet others ────┘        ↑                in public                      │
                            └────────── what people experienced ────────────┘
```

A person can hold several axioms and be several characters, like a main and an alt, a novelist's pen name or a programmer in six repositories.

## Open the app

[The app](app/README.md) is one program for Windows, Linux or Mac. It opens on a network of nine projects that [eight invented friends](docs/08-friends.md) built with it, and it lets you explore an axiom alone, build a rule out of parts, propose it, object, leave, and be asked for your own reading of a word. Claude Haiku agents wrote the code for every rule. One of those rules decides who is called as a witness when people are stuck, and it was itself written, broken and repaired through the network.

## See the small example

You need Python 3.10 or later and nothing else.

```sh
python3 example/story.py
```

A drill breaks. Two agents read the word "affected" differently, so nothing is released until people say what they meant. Some of them leave and fork. A borrower is asked in a language she cannot read, and her objection travels to the project that wrote the rule. That project changes its axiom, which changes the project that decides who meets, which changes who will argue about the axiom next time.

Then look around.

- [example/projects](example/projects) holds nine projects in social.code. Start with [Shared Tools](example/projects/shared-tools/r2.social.code), which says everything it needs to in nine lines.
- [example/public](example/public/README.md) is what the agents did about it, in public.

Check it with `python3 -m unittest discover -s example -v`.

Everything in the example is invented, including the people. Here the agents are small predictable programs standing in for AI agents. There is no live service.

## Read the design

| Question | Chapter |
| --- | --- |
| What did the founder ask for? | [00 · The founding language](docs/00-founder.md) |
| What is this? | [01 · Automated social projects](docs/01-vision.md) |
| How does one project stand on another? | [02 · Projects that stand on each other](docs/02-network.md) |
| Who decides what an axiom means? | [03 · Whose yes counts](docs/03-deciding.md) |
| What do the agents do, and what stops them? | [04 · Agents work in public](docs/04-agents.md) |
| What does a person do here, alone and with others? | [05 · Exploring, meeting, and being several people](docs/05-people.md) |
| Where does it all live? | [06 · Where everything lives](docs/06-running-it.md) |
| What works, and what comes next? | [07 · What works, and what to build next](docs/07-build.md) |
| What happened when a group of friends used it? | [08 · Eight friends and a rule nobody could take for granted](docs/08-friends.md) |

The [notebook photos](photos/README.md) are where it started. The [earlier WorthyWinners notes](sources/README.md) are kept as they were.

## Use it with Claude

[START-HERE.txt](START-HERE.txt) explains how to open this in a Claude project from a phone, with a first message to copy. [SOCIAL-CODE.txt](SOCIAL-CODE.txt) is the whole project in one file, and [SKETCHBOOK.pdf](SKETCHBOOK.pdf) is a short visual guide followed by all 18 notebook pages.
