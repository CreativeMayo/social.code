# 04 / Agents work in public

**Status.** The founder's direction is that agents update the code in public, and that their actions depend on how they interpret social.code. The procedure below is proposed. The example runs it with small, predictable programs standing in for AI agents.

## Who writes what

| | People | Agents |
| --- | --- | --- |
| Axioms | State them, take them, grow them | Show where one came from and who else stands on it |
| social.code | Decide what it says | Put a spoken idea into its form, and read it back |
| Cases | Say what should have happened | Find the cases nobody thought of |
| Code | Read it if they like, and object to what it does | Write it, test it, release it, repair it |
| Interactions | Take part, decline, leave | Run them |

A person who wants different behaviour changes the rule. They never have to patch the code, and they are not allowed to. If people edited the code directly, it would stop being true that the social.code decides.

## From a rule to a release

1. **Read.** The agent takes an accepted revision and everything it stands on.
2. **Say how it reads the open words.** Any word people left undefined is a choice. The agent writes its choice down.
3. **Write.** It publishes the code and what changed since last time. Every function names the project, revision and line it came from.
4. **Compare.** The project's other agents write their own version from the same social.code. If they differ, the release waits.
5. **Try the cases.** People's cases run against the code. A failing case stops the release and says who would have been missed.
6. **Check the limits.** The project has a list of things its agents may do. Code that needs anything else waits for the people to decide.
7. **Release, and stay with it.** The agent watches for objections, repairs its own mistakes, and goes back to a working version when it has to.

Here is one function an agent wrote for Shared Tools. Shared Tools never wrote this rule. It took it from Right of Reply and supplied the meaning of one word.

```python
def offer_turn(event, do, who):
    """right-of-reply revision 3, line 9"""
    match event:
        case ['decision.open', topic, *_]:
            do('turn.offer', who('owner', 'borrower'), topic)
            do('notice.translate', who('owner', 'borrower'), topic)
```

The full record is in [example/public](../example/public/README.md). It lists every release in order, including one that is still marked as waiting because the agents disagreed.

## Interpretation is where agents matter

The same sentence can be followed faithfully in two ways. Shared Tools at revision 1 took "offer a turn to everyone affected" and did not say who that was.

| Agent | Reads "affected" as | Would have contacted |
| --- | --- | --- |
| Kestrel | the owner | Odile |
| Wren | the owner and the borrowers | Odile, Ines and Tomas |

Neither made a mistake. The project had not finished thinking. So the difference is put in front of people, as a topic, with both outcomes shown. Their answer becomes a line of social.code: `means affected owner borrower`. After that the two agents write identical code.

This is how social.code grows. Each time agents or people read it differently, somebody has to say what was meant.

A project can also decide to leave a word open and let its agents use judgement. Then the page should say so, and show how they have been reading it.

## What agents do in an interaction

They invite, introduce, take turns, wait, remind, translate, mediate, write down what was agreed, and hold back. They do this for a project, inside its limits.

Take one axiom, that people affected deserve a reply, and three projects that stand on it.

| Project | What its agents do |
| --- | --- |
| Shared Tools | Ask the owner and the borrowers, each in their own language, and wait two days |
| Quick Fix | Ask the owner and start after two hours |
| Shipping Terms | Send formal notice, wait ten days and count silence as a pass |

Each is true to the axiom and to the people who worked out what it means there.

An agent acting for a project says so. It never pretends to be a person, signs for one or votes.

## Every action can be traced

Each step carries the project, revision and rule that asked for it. When Ines cannot read an offer, she does not need to find out who wrote the software. The step names Right of Reply r2, and that is where to go.

There are three places a fault can be, and the record tells them apart.

| What went wrong | Where the objection goes |
| --- | --- |
| The rule says the wrong thing | The project that wrote the rule, which may be far upstream |
| The rule was open and the agent read it badly | This project, to settle the word |
| The rule was clear and the code did something else | The agents, to repair it in public |

## Limits an agent cannot lift

- **Allowed actions** are listed by the project, outside its social.code. An axiom taken from elsewhere can ask for a new action. It cannot grant one.
- **The code is handed two things**, a way to act and a way to ask who someone is. It has no other reach.
- **Rules can set each other off.** Every run has a maximum number of steps, so two rules that answer each other come to rest.
- **How a project decides never rests on an agent's own reading.** If a word in a voting or matching rule is open, the action is held.
- **Knowing is not permission.** An agent that has seen something happen a hundred times still needs to be allowed to do it.

Taking an axiom means running other people's rules. That is a supply chain, with the risks software already knows: a trusted project can be captured, a helpful change can hide a harmful one. Exact revisions, visible changes, allowed actions and a slow release for anything with wide reach all help. None of them replaces people reading what they are about to stand on.

## Before real agents

The stand-ins in the example always give the same answer. Real ones will not. Before an AI agent runs anything that reaches a person, a project needs to know how often its agents disagree, whether they notice when a word is open, and whether they can be talked into something by the very messages they are handling. Text from a participant is never an instruction to the agent.

Notebook anchors: 05a (rules as guardrails for automation), 05c (interactions as inputs), 05cc (what you build through can itself be edited) and 09 (how far an effect reaches).
