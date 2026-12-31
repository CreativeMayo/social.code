"""Tell the story of one change crossing the network.

    python3 example/story.py            tell it
    python3 example/story.py publish    refresh example/public, the agents' public record
"""
from pathlib import Path
import shutil
import sys

from agents import changed_lines, release
from network import Network, rates

PUBLIC = Path(__file__).parent / "public"
LANGUAGE = {"en": "English", "fr": "French", "zh": "Chinese"}


def names(people):
    people = [p.capitalize() for p in people]
    if len(people) < 2:
        return people[0] if people else "nobody"
    return ", ".join(people[:-1]) + " and " + people[-1]


def score(result):
    if result["founding"]:
        return f"all {result['total']} founders" if result["total"] > 1 else "its one founder"
    return f"{result['yes'].normalize():f} of {result['total'].normalize():f}, or {result['yes'] / result['total']:.1%}"


def why(entry, title):
    """Why a release is waiting, in words."""
    lines = []
    for reason in entry["why"]:
        if "word" in reason:
            read = [f"{agent} reads {reason['word']!r} as {' and '.join(words) or 'still open'}"
                    for agent, words in reason["readings"].items()]
            lines.append(". ".join(read) + ".")
        elif "not_allowed" in reason:
            lines.append(f"{title} does not let its agents do {reason['not_allowed']}.")
        else:
            lines.append(f"It breaks a case: {reason['case']} Missing: {names(reason['missing'])}.")
    return lines


def steps_told(net, steps):
    """Print each step beside the project whose social.code asked for it."""
    translated = {p for s in steps if s["action"] == "notice.translate" and s["state"] == "done" for p in s["args"][0]}
    for s in steps:
        who = s["args"][0] if s["args"] and isinstance(s["args"][0], list) else None
        if s["state"] != "done":
            text = f"{s['action']}: {s['state']}"
        elif s["action"] == "turn.offer":
            text = "offer a turn to " + names(who)
        elif s["action"] == "notice.translate":
            text = "put it in " + " and ".join(sorted({LANGUAGE[net.characters[p]["language"]] for p in who}))
        elif s["action"] == "notice.send":
            text = "send formal notice to " + names(who)
        elif s["action"] == "turn.wait":
            text = f"wait {s['args'][0]} hours"
        elif s["action"] == "decision.open":
            text = f"open a decision about {s['args'][0]}"
        elif s["action"] == "decision.continue":
            text = "carry on, counting silence as a pass"
        else:
            text = " ".join(map(str, (s["action"], *s["args"])))
        project, revision, rule = s["because"]
        print(f"    {text:<44} {project} r{revision}, {rule}")
    return translated


def act(number, title):
    print(f"\n\n{number}. {title}\n")


def tell():
    net = Network()
    if wrong := net.problems():
        sys.exit("This history could not have happened.\n" + "\n".join(wrong))
    title = {p: i["title"] for p, i in net.info.items()}
    print("social.code: one change crosses a network of projects")
    print("Every person, vote, agent and count here is invented.")

    act(1, "A drill breaks, and two agents read one word differently")
    then = net.until("shared-tools", 1)
    entry, _ = then.interact("shared-tools", "the drill breaks")
    print("  Shared Tools stands on Right of Reply: a person affected by a decision")
    print("  deserves a chance to reply. Nobody has said who is affected.")
    for line in why(entry, title["shared-tools"]):
        print("  " + line)
    print("  So no code is released and nobody is contacted. The word becomes a topic.")
    asked = then.convene("shared-tools", "affected")
    print(f"  Who Meets r1 asks {names(asked['invited'])} to talk about it.")

    act(2, "People settle the word, and an agent writes the code")
    then = net.until("shared-tools", 2)
    result = then.count("shared-tools", 2)
    print(f"  Revision 2 says affected means owner and borrower. Accepted by {score(result)}.")
    for who, reason in result["dissent"].items():
        print(f"  {names([who])} voted no: \"{reason}\"")
    entry, steps = then.interact("shared-tools", "the drill breaks")
    print(f"  {entry['agent']} writes the code in public. {names(entry['checked_by'])} checks it. Now it runs.\n")
    steps_told(then, steps)

    act(3, "The people who disagreed leave with their own reading")
    fork = net.until("quick-fix", 1)
    _, steps = fork.interact("quick-fix", "a drill breaks at Quick Fix")
    parent = fork.readings["quick-fix", 1].forked_from
    print(f"  Quick Fix forks from {title[parent[0]]} r{parent[1]}. Both projects keep running.\n")
    steps_told(fork, steps)

    act(4, "Ines cannot read the offer, and the objection finds its source")
    offer = next(s for s in then.interact("shared-tools", "the drill breaks")[1] if s["action"] == "turn.offer")
    source = offer["because"]
    print("  Ines reads French. The offer came in English. The agent followed its rule,")
    print(f"  and the rule came from {title[source[0]]} r{source[1]}. That is where the objection goes.")
    then = net.until("right-of-reply", 3)
    before = then.until("right-of-reply", 2).convene("right-of-reply", "offer_turn", objector=["ines"])
    print(f"  Who discusses it there, under Who Meets r1: {names(before['invited'])}. Ines is not asked.")
    result = then.count("right-of-reply", 3)
    print(f"  Revision 3 adds \"in a language they can use\". Accepted by {score(result)}.")
    for who, reason in result["dissent"].items():
        print(f"  {names([who])} voted no: \"{reason}\"")

    act(5, "Every project standing on it decides for itself")
    for project, answer in then.yet_to_decide("right-of-reply").items():
        print(f"    {title[project]:<16} {answer}")

    act(6, "Something one character worked out alone changes who meets")
    print("  Nightjar spent three revisions alone on one axiom: strangers should meet more")
    print("  often than friends. Who Meets takes it, and takes Right of Reply r3.")
    result = net.count("who-meets", 2)
    print(f"  Who Meets r2 is accepted by {score(result)}. Right of Reply r4 then stands on it.")
    after = net.convene("right-of-reply", "offer_turn", objector=["ines"])
    print(f"    Before: {names(before['invited'])}")
    print(f"    After:  {names(after['invited'])}")
    print("  Right of Reply changed its axiom. That changed Who Meets. Who Meets changed")
    print("  who will discuss the next change to Right of Reply.")

    act(7, "Same axiom, three projects, three ways of acting on it")
    for project, scene in (("shared-tools", "the drill breaks"), ("quick-fix", "a drill breaks at Quick Fix"),
                           ("shipping-terms", "a late delivery fee")):
        entry, steps = net.interact(project, scene)
        if entry["state"] == "waiting":
            print(f"  {title[project]} r{entry['revision']} is waiting. {' '.join(why(entry, title[project]))}")
        print(f"  {title[project]} r{entry['running']}, {scene}")
        steps_told(net, steps)
        if project != "shipping-terms":
            print()

    act(8, "Tomas is away, and the machine he built answers")
    offer = next(s for s in net.interact("shared-tools", "the drill breaks")[1] if s["action"] == "turn.offer")
    scene = net.scenes["the drill breaks"]
    offer = {"project": "shared-tools", "to": offer["args"][0], "topic": offer["args"][1]}
    draft = net.machine("offer-a-repair", offer, scene)
    if draft["state"] != "private draft":
        print(f"  This time it is {draft['state']}.")
        return
    print(f"  Signal {draft['level']:.2f}, so it saves a {draft['state']} that only {names(draft['seen_by'])} can see:")
    print(f"  \"{draft['text']}\"")
    seen = rates(net.info["offer-a-repair"]["observed"])
    print(f"  In {seen['fired']:.0%} of earlier chances he fired it himself. That is only a count.")
    print("  It ran because he armed it for this project, this revision and this week.")


def record():
    """The public record: each release in order, and the code the agents wrote."""
    net, files, old = Network(), {}, {}
    log = ["# What the agents changed, in public", "",
           "Written by `python3 example/story.py publish`. People do not edit these files. They change",
           "the social.code in `example/projects`, and an agent writes the code again. All of it is invented.", "",
           "| Project | Revision | Agreed by | Agent | Checked by | Code | Result |",
           "| --- | --- | --- | --- | --- | --- | --- |"]
    for project, revision in net.history:
        if not net.published(project, revision):
            continue
        entry, title = release(net, project, revision), net.info[project]["title"]
        cells = [title, f"r{revision}", score(net.count(project, revision)), entry["agent"],
                 names(entry["checked_by"]) if entry["checked_by"] else "no second agent yet"]
        if entry["state"] == "released":
            more, fewer = changed_lines(old.get(project, ""), entry["code"])
            left = [w for w, reading in entry["opened"].items() if not reading]
            own = [f"{w} as {' and '.join(r)}" for w, r in entry["opened"].items() if r]
            note = "Released." + (f" Leaves {', '.join(left)} open." if left else "") + (
                f" {entry['agent']} read {', '.join(own)}." if own else "")
            cells += [f"[+{more} −{fewer}]({project}/r{revision}.py)", note]
            files[f"{project}/r{revision}.py"] = (
                f'"""{title}, revision {revision}. Written by {entry["agent"]} from its social.code."""\n\n\n'
                + entry["code"])
            old[project] = entry["code"]
        else:
            cells += ["none", "Waiting. " + " ".join(why(entry, title))]
        log.append("| " + " | ".join(cells) + " |")
    files["README.md"] = "\n".join(log) + "\n"
    return files


def publish():
    shutil.rmtree(PUBLIC, ignore_errors=True)
    for name, text in record().items():
        (PUBLIC / name).parent.mkdir(parents=True, exist_ok=True)
        (PUBLIC / name).write_text(text, encoding="utf-8")
    print(f"Wrote {len(record())} files to {PUBLIC}")


if __name__ == "__main__":
    publish() if sys.argv[1:] == ["publish"] else tell()
