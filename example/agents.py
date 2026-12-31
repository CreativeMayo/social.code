"""Agents write each project's code from its social.code, in public.

A person never edits what comes out of here. They change the social.code, and
an agent writes the code again. The agents below are small and predictable so
that the example can be tested. They stand in for the AI agents of the design.
"""
import difflib
import keyword
import re

from social_code import SocialCodeError, Word

CIRCLES = ("members", "outsider", "unconnected", "objector", "reader")
LIMIT = 60  # actions in one run, so two rules that answer each other must stop


def write_code(net, project, revision, agent, only=None):
    """Return (code, opened). `opened` holds each word the agent had to read for itself."""
    opened, parts, table = {}, [], []
    for rule, home in net.rules_in_force(project, revision):
        if only and all(w.target != only for w in rule.whens):
            continue
        parts.append(_function(net, (project, revision), rule, home, agent, opened))
        table.append(f"    ({rule.name}, {home[0]!r}, {home[1]}),")
    code = "\n\n".join(parts) + "\n\nRULES = [\n" + "\n".join(table) + "\n]\n"
    return code, opened


def _function(net, here, rule, home, agent, opened):
    lines = [f"def {_name(rule.name)}(event, do, who):",
             f'    """{home[0]} revision {home[1]}, line {rule.line}"""',
             "    match event:"]
    for when in rule.whens:
        caught = {a: _name(a) for a in when.args if isinstance(a, Word)}
        if len(caught) < sum(isinstance(a, Word) for a in when.args):
            raise SocialCodeError(f"line {when.line}: a when cannot catch the same word twice")
        shape = [repr(when.target)] + [caught.get(a) if isinstance(a, Word) else repr(a) for a in when.args]
        lines.append(f"        case [{', '.join(shape)}, *_]:")
        for then in rule.thens:
            args = [repr(then.target)]
            for a in then.args:
                if not isinstance(a, Word):
                    args.append(repr(a))
                elif a in caught:
                    args.append(caught[a])
                else:
                    args.append(f"who({', '.join(map(repr, _circles(net, here, home, a, agent, opened)))})")
            lines.append(f"            do({', '.join(args)})")
    return "\n".join(lines)


def _circles(net, here, home, word, agent, opened):
    """A word means what the project that wrote the rule says. If it left the
    word open, the project using the rule decides. Only then does the agent."""
    for place in (home, here):
        if circles := net.settled(place, word):
            return circles
    if word in CIRCLES:
        return (word,)
    opened[str(word)] = tuple(agent.get("reads", {}).get(word, ()))
    return opened[str(word)] or (str(word),)


def _name(word):
    name = re.sub(r"\W", "_", word)
    return name + "_" if keyword.iskeyword(name) or name in ("event", "do", "who") else name


def run(code, event, circles, allow):
    """Run agent-written code on one event. Each step says which rule asked for it."""
    space = {"__builtins__": {}}  # the code is handed `do` and `who`, and nothing else
    exec(compile(code, "<agent-written>", "exec"), space)
    steps = []

    def who(*names):
        missing = [n for n in names if n not in circles]
        if missing:
            return Unsettled(missing[0])
        return list(dict.fromkeys(p for n in names for p in circles[n]))

    def send(event):
        for rule, project, revision in space["RULES"]:
            def do(action, *args, _because=(project, revision, rule.__name__)):
                if len(steps) >= LIMIT:
                    return
                blank = next((a for a in args if isinstance(a, Unsettled)), None)
                state = (f"held, nobody has settled {blank.word!r}" if blank
                         else "done" if action in allow else "refused, this project does not allow it")
                steps.append({"action": action, "args": args, "because": _because, "state": state})
                if state == "done":
                    send([action, *args])
            rule(event, do, who)

    send(list(event))
    return steps


class Unsettled:
    def __init__(self, word):
        self.word = word


def release(net, project, revision):
    """One agent writes. The project's other agents write it too, and compare."""
    entry = {"project": project, "revision": revision, "why": []}
    info, tries = net.info[project], []
    for agent in info["agents"]:
        tries.append((agent["name"], *write_code(net, project, revision, agent)))
    writer, code, opened = tries[0]
    entry.update(agent=writer, checked_by=[t[0] for t in tries[1:]], code=code, opened=opened)
    for name, other_code, other_opened in tries[1:]:
        if other_code != code:
            for word in sorted(opened.keys() | other_opened.keys()):
                if opened.get(word) != other_opened.get(word):
                    entry["why"].append({"word": word, "readings": {
                        writer: opened.get(word, ()), name: other_opened.get(word, ())}})
    wanted = set(re.findall(r"^            do\('([\w.]+)'", code, re.M))
    for action in sorted(wanted - set(info["allow"])):
        entry["why"].append({"not_allowed": action})
    for case in info.get("cases", []):
        if revision < case["from_revision"] or entry["why"]:
            continue
        scene = net.scenes[case["scene"]]
        steps = run(code, scene["event"], net.circles(project, revision, scene["circles"]), info["allow"])
        reached = {p for s in steps if s["action"] == case["action"] and s["state"] == "done" for p in s["args"][0]}
        if missing := sorted(set(case["includes"]) - reached):
            entry["why"].append({"case": case["says"], "missing": missing})
    entry["state"] = "waiting" if entry["why"] else "released"
    return entry


def changed_lines(old, new):
    diff = [d for d in difflib.ndiff(old.splitlines(), new.splitlines()) if d[0] in "+-"]
    return sum(d[0] == "+" for d in diff), sum(d[0] == "-" for d in diff)
