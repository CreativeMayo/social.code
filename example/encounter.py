"""A deterministic walk through one social.code interpretation. Python 3.10+.

All facts, ballots and grants are synthetic, local and assumed authenticated.
There is no network, automatic release, geolocation, account or message delivery.
"""
from decimal import Decimal as D
import json
from pathlib import Path


def load_case():
    return json.loads(Path(__file__).with_name("repair.json").read_text(encoding="utf-8"))


def tally(case):
    """Use the frozen prior policy. Endorsements and ballots are different."""
    members, policy = case["members"], case["policy"]
    names = {m["name"] for m in members}
    if not names or len(names) != len(members):
        raise ValueError("invalid electorate")
    votes = {}
    for who, choice in case["ballots"]:
        if who not in names or who in votes or choice not in ("yes", "no"):
            raise ValueError("unknown member, duplicate ballot or invalid choice")
        votes[who] = choice
    oldest = max(m["years"] for m in members)
    weights = {}
    for member in members:
        who = member["name"]
        peers = (set(member["endorsed_by"]) & names) - {who}
        senior = member["years"] == oldest
        trusted = len(peers) >= policy["trust_endorsements"]
        weights[who] = (D(policy["longest"]) if senior else D(1)) * (
            D(policy["trust_multiplier"]) if trusted else D(1))
    total = sum(weights.values())
    yes = sum((weights[n] for n in votes if votes[n] == "yes"), D(0))
    adopted = len(votes) >= policy["quorum"] and yes >= total * D(policy["support"])
    return dict(weights=weights, yes=yes, total=total, adopted=adopted)


def active_release(case, decision):
    proposal = case["proposed"]
    if decision["adopted"] and proposal["tests_passed"] and not proposal["dispute_hold"]:
        return proposal
    return case["prior"]


def encounter(case, release):
    """Private test trace. Never expose a participant's rejection reason to a peer."""
    a, b = case["people"]
    if a["name"] == b["name"]:
        return {"outcome": "same person"}
    for person in (a, b):
        if not person["axioms"]:
            return {"outcome": "solo only"}
        if (case["axiom"]["id"] not in person["axioms"]
                or person["group"] != case["community"]
                or not person["projection"] or person["blocked"]):
            return {"outcome": "ineligible"}
        start, end = person["available"]
        if not start <= case["clock_minute"] < end:
            return {"outcome": "outside time window"}
    weights = {k: D(v) for k, v in case["axes"].items()}
    if sum(weights.values()) != 1 or min(weights.values()) < 0:
        raise ValueError("invalid dimension weights")
    distance = D(0)
    for axis, weight in weights.items():
        x, y = (p["values"].get(axis) for p in (a, b))
        if x is None or y is None:
            return {"outcome": "missing dimension"}
        if not (0 <= D(x) <= 1 and 0 <= D(y) <= 1):
            raise ValueError("coordinate outside [0,1]")
        distance += weight * abs(D(x) - D(y))
    result = {"distance": distance, "rule": release["rule"]}
    if distance > D(release["radius"]):
        return dict(result, outcome="too far")
    if not (a["accept"] and b["accept"]):
        return dict(result, outcome="offer closed")
    return dict(result, outcome="meeting", topic=case["topic"])


def compose(machine, event, minute):
    """Local rehearsal or private calculation. A string is a draft only."""
    if machine["trigger"] != event["kind"] or machine["group"] != event["group"]:
        return None
    age = minute - event["minute"]
    if age < 0 or machine["half_life_minutes"] <= 0 or not 0 <= event["strength"] <= 1:
        return None
    level = event["strength"] * machine["gain"] * (2 ** (-age / machine["half_life_minutes"]))
    if level < machine["gate"]:
        return None
    return {"level": round(level, 4), "draft": " ".join(machine["clauses"][machine["aim"]])}


def authorised(case, release, minute):
    g, m, event = case["grant"], case["machine"], case["event"]
    return (not g["revoked"] and g["start"] <= event["minute"] <= minute < g["end"]
            and g["machine"] == m["id"] and g["owner"] == m["owner"]
            and g["kind"] == event["kind"] == m["trigger"]
            and g["group"] == event["group"] == m["group"] == case["community"]
            and g["release"] == release["release"] and g["effect"] == "private_draft")


def offline(case, minute, journal, before_save=None):
    """One local worker. This later event has its own scope, separate from a live match."""
    def permitted():
        return authorised(case, active_release(case, tally(case)), minute)

    if not permitted():
        return {"outcome": "not authorised"}
    key = (case["machine"]["owner"], case["machine"]["id"], case["event"]["id"])
    if key in journal:
        return journal[key]
    draft = compose(case["machine"], case["event"], minute)
    if before_save is not None:
        before_save()  # test a revocation between computation and commit
    if not permitted():
        return {"outcome": "not authorised"}
    receipt = dict(outcome="private draft", **draft) if draft else {"outcome": "quiet"}
    journal[key] = receipt
    return receipt


def rates(history):
    n, f, ii = (history[k] for k in ("opportunities", "firings", "narrative_ii"))
    if not 0 <= ii <= f <= n:
        raise ValueError("inconsistent observation counts")
    return {"fired": f / n if n else None, "ii": ii / n if n else None,
            "ii_given_fired": ii / f if f else None}


def run(case):
    decision = tally(case)
    active = active_release(case, decision)
    now = case["event"]["minute"]
    live = encounter(case, active)
    trace = {"decision": decision, "active": active["release"],
             "under_previous": encounter(case, case["prior"]), "under_active": live}
    if live["outcome"] == "meeting":
        trace["rehearsal"] = compose(case["machine"], case["event"], now)
    # A separate, pre-authorised workshop event can arrive even without a meeting.
    trace["offline_replay"] = offline(case, now, {})
    trace["ten_minutes_later"] = compose(case["machine"], case["event"], now + 10)
    trace["observed_only"] = rates(case["manual_history"])
    return trace


if __name__ == "__main__":
    print(json.dumps(run(load_case()), default=str, ensure_ascii=False, indent=2))
