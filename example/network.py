"""Projects that stand on each other, and the people in them. Python 3.10+.

Everything is local and invented. Nothing here contacts anyone or anything.
Run example/story.py to see it work.
"""
from decimal import Decimal as D
import json
from pathlib import Path

from agents import release, run, write_code
from social_code import SocialCodeError, Word, parse

HERE = Path(__file__).parent


class Network:
    """Every project's accepted social.code, up to one moment in its history."""

    def __init__(self, history=None, folder=HERE):
        shared = json.loads((folder / "network.json").read_text(encoding="utf-8"))
        self.folder, self.characters, self.scenes = folder, shared["characters"], shared["scenes"]
        self.history = [tuple(h) for h in (shared["history"] if history is None else history)]
        self.info, self.readings = {}, {}
        for project, revision in self.history:
            self.info.setdefault(project, json.loads(
                (folder / "projects" / project / "project.json").read_text(encoding="utf-8")))
            text = (folder / "projects" / project / f"r{revision}.social.code").read_text(encoding="utf-8")
            self.readings[project, revision] = parse(text)

    def until(self, project, revision):
        """The network at the moment this revision had just been accepted."""
        return Network(self.history[:self.history.index((project, revision)) + 1], self.folder)

    def current(self, project):
        return max(r for p, r in self.history if p == project)

    def published(self, project, revision=None):
        first = self.info[project]["published_from"]
        return first is not None and (revision or self.current(project)) >= first

    # Standing on each other

    def links(self, project, revision):
        return [(a.project, a.revision) for a in self.readings[project, revision].links]

    def lineage(self, project, revision):
        """Everything this revision stands on, however far down."""
        found = []
        for link in self.links(project, revision):
            for key in (link, *self.lineage(*link)):
                if key not in found:
                    found.append(key)
        return found

    def rules_in_force(self, project, revision):
        """The project's own rules, then the public rules of each axiom it takes.
        Writing a rule with the same name is how a project gives its own reading."""
        own = self.readings[project, revision].rules
        found = [(rule, (project, revision)) for rule in own.values()]
        homes = {name: (project, revision) for name in own}
        for link in self.links(project, revision):
            for rule in self.readings[link].rules.values():
                if rule.layer != "public" or homes.get(rule.name) == (project, revision):
                    continue
                if rule.name in homes:
                    raise SocialCodeError(f"{project} takes {rule.name} from both {homes[rule.name][0]} "
                                          f"and {link[0]}. It has to write its own reading.")
                homes[rule.name] = link
                found.append((rule, link))
        return found

    def settled(self, key, word):
        """What this revision says a word means, or None if it leaves it open.
        Taking an axiom never brings its words along unasked."""
        meaning = self.readings[key].means.get(word)
        if meaning is None or isinstance(meaning, tuple):
            return meaning
        return self.settled((meaning.project, meaning.revision), word)

    def problems(self):
        """Reasons this history could not have happened."""
        found, seen, last = [], set(), {}
        for project, revision in self.history:
            key, reading = (project, revision), self.readings[project, revision]
            if (reading.project, reading.revision) != key:
                found.append(f"{project} r{revision}: the file says {reading.project} r{reading.revision}")
            if revision != last.get(project, 0) + 1:
                found.append(f"{project} r{revision}: a revision is missing before it")
            for link in self.links(*key) + ([reading.forked_from] if reading.forked_from else []):
                if link not in seen:
                    found.append(f"{project} r{revision}: {link[0]} r{link[1]} was not accepted yet")
                elif not self.published(*link):
                    found.append(f"{project} r{revision}: {link[0]} r{link[1]} was never published")
            if not found:
                self.rules_in_force(*key)
                then = self.until(*key)
                if not then.count(project, revision)["accepted"]:
                    found.append(f"{project} r{revision}: its members did not accept it")
                rule = then.policy(project, revision)
                if not {"accept.quorum", "accept.share"} <= rule.keys():
                    found.append(f"{project} r{revision}: no rule says how it can change")
                elif rule["accept.quorum"] > len(then.members(project, revision)):
                    found.append(f"{project} r{revision}: it has too few members to ever change")
            seen.add(key)
            last[project] = revision
        return found

    # Who decides: public_keys(sum)

    def members(self, project, revision=None):
        revision = revision or self.current(project)
        return [m for m in self.info[project]["members"]
                if m.get("from_revision", 1) <= revision <= m.get("until_revision", revision)]

    def policy(self, project, revision):
        """The counting rule comes from social.code like every other rule."""
        steps = self.ask(project, revision, ["reading.proposed"])
        return {s["action"]: s["args"][0] for s in steps if s["state"] == "done"}

    def count(self, project, revision):
        """Weigh the ballots for a revision under the rules of the one before it."""
        members = {m["name"]: m for m in self.members(project, revision)}
        votes = {}
        for who, choice, *reason in self.info[project]["ballots"].get(str(revision), []):
            if who not in members or who in votes or choice not in ("yes", "no"):
                raise ValueError(f"{project} r{revision}: cannot count the ballot from {who}")
            votes[who] = (choice, *reason)
        dissent = {w: v[1] if len(v) > 1 else "" for w, v in votes.items() if v[0] == "no"}
        if revision == 1:  # nobody accepted an earlier rule, so every founder has to agree
            agreed = sum(v[0] == "yes" for v in votes.values())
            return {"founding": True, "yes": agreed, "total": len(members),
                    "accepted": agreed == len(members) > 0, "dissent": dissent}
        rule = {k: D(str(v)) for k, v in self.policy(project, revision - 1).items()}
        longest, weights = max(m["years"] for m in members.values()), {}
        for name, member in members.items():
            peers = (set(member["endorsed_by"]) & members.keys()) - {name}
            senior = member["years"] == longest
            weight = D(1) if peers or senior else rule.get("weight.newcomer", D(1))
            weight *= rule.get("weight.longest", D(1)) if senior else 1
            weight *= rule.get("weight.trusted", D(1)) if len(peers) >= 2 else 1
            weights[name] = weight
        total = sum(weights.values())
        yes = sum((weights[n] for n, v in votes.items() if v[0] == "yes"), D(0))
        accepted = len(votes) >= rule["accept.quorum"] and yes >= total * rule["accept.share"] and yes > 0
        return {"founding": False, "weights": weights, "yes": yes, "total": total,
                "accepted": accepted, "dissent": dissent}

    # What the agents do

    def circles(self, project, revision, given=()):
        """The groups of people a rule can name, for one project at one moment."""
        inside = {m["name"] for m in self.members(project, revision)}
        public = [p for p in self.info if self.published(p)]
        everyone = {m["name"] for p in public for m in self.members(p)}
        near = {m["name"] for p in public for m in self.members(p)
                if inside & {x["name"] for x in self.members(p)}}
        willing = {c for c in everyone if self.characters[c].get("open_to_strangers")}
        return {"members": sorted(inside), "outsider": sorted(willing - inside),
                "unconnected": sorted(willing - near - inside), **dict(given)}

    def ask(self, project, revision, event, given=()):
        """Run only the rules that answer one kind of event, such as a dispute.
        They work even while the rest of a release waits, so they never rest on
        an agent's own reading. A word that people left open is simply held."""
        code, _ = write_code(self, project, revision, {}, only=event[0])
        return run(code, event, self.circles(project, revision, given), self.info[project]["allow"])

    def interact(self, project, scene):
        """Agents run one interaction. If the newest revision is waiting, the
        last one that was released keeps running. If there is none, nothing does."""
        scene, newest = self.scenes[scene], release(self, project, self.current(project))
        for revision in range(self.current(project), 0, -1):
            entry = release(self, project, revision)
            if entry["state"] == "released":
                circles = self.circles(project, revision, scene["circles"])
                steps = run(entry["code"], scene["event"], circles, self.info[project]["allow"])
                return dict(newest, running=revision), steps
        return dict(newest, running=None), []

    def convene(self, project, topic, objector=(), declines=()):
        """Who is asked to talk about a dispute. A refusal is never explained to the others."""
        steps = self.ask(project, self.current(project), ["reading.disputed", topic], {"objector": list(objector)})
        invited = list(dict.fromkeys(p for s in steps if s["state"] == "done" for p in s["args"][0]))
        coming = [p for p in invited if p not in declines]
        return {"topic": topic, "invited": invited, "coming": coming, "public_note": f"{len(coming)} came"}

    def who_stands_on(self, project):
        """Each published project that takes this one as an axiom, and at which revision."""
        return {other: revision for other in self.info if self.published(other)
                for name, revision in self.links(other, self.current(other)) if name == project}

    def yet_to_decide(self, project):
        """Those standing on an older revision than the current one, and what they say."""
        waiting = {}
        for other, revision in self.who_stands_on(project).items():
            if revision < self.current(project):
                stays = [s for s in self.info[other].get("stays", []) if s["on"] == [project, revision]]
                waiting[other] = f"stays on r{revision}. {stays[0]['why']}" if stays else "has not decided"
        return waiting

    # A person's place in it

    def projects_of(self, character):
        return [p for p in self.info if self.published(p) and character in [m["name"] for m in self.members(p)]]

    def topics(self, one, other):
        """Rules two characters both live under, but read differently."""
        found = []
        for a in self.projects_of(one):
            for b in self.projects_of(other):
                if a == b:
                    continue
                mine, theirs = ({r.name: (home, self._words(p, r, home)) for r, home in
                                 self.rules_in_force(p, self.current(p))} for p in (a, b))
                found += [(name, a, b) for name in mine if name in theirs and mine[name] != theirs[name]]
        return found

    def _words(self, project, rule, home):
        key = (project, self.current(project))
        return [self.settled(home, w) or self.settled(key, w) for t in rule.thens for w in t.args if isinstance(w, Word)]

    def machine(self, project, offer, scene):
        """A character's own project answers an offer while they are away.
        How often it fired before is never consulted. Only the owner's say-so is."""
        info, revision = self.info[project], self.current(project)
        armed, owner = info.get("armed"), info["members"][0]["name"]
        if (not armed or armed["revision"] != revision or offer["project"] not in armed["projects"]
                or owner not in offer["to"] or scene["date"] > armed["until"]):
            return {"state": "asleep"}
        entry = release(self, project, revision)
        steps = run(entry["code"], ["turn.offer", owner, offer["topic"]],
                    self.circles(project, revision), info["allow"])
        dial = {s["action"]: s["args"][0] for s in steps if s["state"] == "done"}
        level = scene["strength"] * dial["signal.gain"] * 2 ** (-scene["minutes_late"] / dial["signal.fade"])
        if level < dial["signal.gate"] or "reply.draft" not in dial:
            return {"state": "quiet", "level": round(level, 3)}
        return {"state": "private draft", "level": round(level, 3), "text": dial["reply.draft"], "seen_by": [owner]}

    def public_view(self):
        """All that anyone outside can see. Private projects and early drafts are absent."""
        return {p: {"title": self.info[p]["title"], "revision": self.current(p),
                    "stands_on": self.links(p, self.current(p)), "members": [m["name"] for m in self.members(p)]}
                for p in self.info if self.published(p)}


def rates(seen):
    chances, fired, draft = seen["chances"], seen["fired"], seen["this_draft"]
    if not 0 <= draft <= fired <= chances:
        raise ValueError("these counts cannot all be true")
    return {"fired": fired / chances if chances else None, "this_draft": draft / chances if chances else None,
            "this_draft_when_fired": draft / fired if fired else None}
