import contextlib
import io
import json
from pathlib import Path
import re
import unittest
from unittest.mock import patch

from agents import LIMIT, release, run, write_code
from network import HERE, Network, rates
from social_code import SocialCodeError, parse
import story

ROOT = HERE.parent


class Language(unittest.TestCase):
    def test_every_rule_in_the_notes_still_reads(self):
        """The earlier notes promised that their examples would be run through the parser."""
        blocks = [(p.name, b) for folder in ("sources", "docs") for p in sorted((ROOT / folder).glob("*.md"))
                  for b in re.findall(r"```socialcode\n(.*?)```", p.read_text(encoding="utf-8"), re.S)]
        self.assertGreater(len(blocks), 30)
        for name, block in blocks:
            with self.subTest(name):
                parse(block)

    def test_an_axiom_is_stated_or_taken(self):
        r = parse('project a revision 1\naxiom x "Say it."\naxiom y from b revision 3\n')
        self.assertEqual(r.axioms["x"].text, "Say it.")
        self.assertEqual([(a.project, a.revision) for a in r.links], [("b", 3)])

    def test_errors_name_the_line(self):
        for text, line in (("  when a.b\n", 1), ("rule a:\n  when x.y\n", 1), ("hello\n", 1),
                           ("rule a:\n  when x.y\n  then z.z\nrule a:\n", 4), ('rule a:\n  when x.y "open\n', 2),
                           ("means stranger from nowhere\n", 1), ("rule a:\n  @scale ss9\n", 2)):
            with self.subTest(text), self.assertRaisesRegex(SocialCodeError, f"line {line}:"):
                parse(text)


class Standing(unittest.TestCase):
    """Projects standing on each other."""
    def setUp(self):
        self.net = Network()

    def test_the_history_holds_together(self):
        self.assertEqual(self.net.problems(), [])

    def test_projects_form_a_circle_and_revisions_never_do(self):
        stands = {p: {q for (a, r) in self.net.history if a == p for q, _ in self.net.links(a, r)} for p in self.net.info}
        self.assertIn("who-meets", stands["right-of-reply"])
        self.assertIn("right-of-reply", stands["who-meets"])
        for key in self.net.history:
            self.assertNotIn(key, self.net.lineage(*key))

    def test_a_revision_cannot_stand_on_a_later_one(self):
        history = self.net.history.copy()
        history.remove(("right-of-reply", 3))
        history.append(("right-of-reply", 3))
        self.assertTrue(any("not accepted yet" in p for p in Network(history).problems()))

    def test_nobody_can_stand_on_private_work(self):
        self.net.info["strangers-first"]["published_from"] = None
        self.assertTrue(any("never published" in p for p in self.net.problems()))

    def test_only_public_rules_travel(self):
        names = [r.name for r, _ in self.net.rules_in_force("who-meets", 2)]
        self.assertNotIn("only_me", names)
        self.assertIn("offer_turn", names)

    def test_a_rule_with_the_same_name_is_a_local_reading(self):
        homes = {r.name: home for r, home in self.net.rules_in_force("shipping-terms", 1)}
        self.assertEqual(homes["offer_turn"], ("shipping-terms", 1))
        self.assertEqual(homes["passing_is_fine"], ("right-of-reply", 2))

    def test_two_axioms_with_the_same_rule_need_a_decision(self):
        self.net.readings["fair-count", 1].rules["offer_turn"] = self.net.readings["right-of-reply", 3].rules["offer_turn"]
        with self.assertRaisesRegex(SocialCodeError, "write its own reading"):
            self.net.rules_in_force("shared-tools", 3)

    def test_taking_an_axiom_does_not_bring_its_words_along(self):
        """Who Meets says affected means the objector. Right of Reply takes Who Meets and still leaves it open."""
        self.assertEqual(self.net.settled(("who-meets", 2), "affected"), ("objector",))
        self.assertIsNone(self.net.settled(("right-of-reply", 4), "affected"))
        self.assertEqual(self.net.settled(("who-meets", 2), "stranger"), ("unconnected",))

    def test_a_new_revision_is_offered_and_never_forced(self):
        then = self.net.until("right-of-reply", 3)
        waiting = then.yet_to_decide("right-of-reply")
        self.assertEqual(set(waiting), {"who-meets", "plain-words", "shared-tools", "quick-fix", "shipping-terms"})
        self.assertIn("stays on r2", waiting["shipping-terms"])
        _, steps = then.interact("shared-tools", "the drill breaks")
        self.assertNotIn("notice.translate", [s["action"] for s in steps])

    def test_anyone_can_ask_who_stands_on_a_project(self):
        self.assertEqual(self.net.who_stands_on("right-of-reply"), {
            "who-meets": 3, "plain-words": 1, "shared-tools": 3, "quick-fix": 2, "shipping-terms": 2})

    def test_a_fork_keeps_its_origin_and_leaves_the_original_alone(self):
        self.assertEqual(self.net.readings["quick-fix", 1].forked_from, ("shared-tools", 1))
        self.assertEqual(self.net.readings["shared-tools", 3].means["affected"], ("owner", "borrower"))


class Deciding(unittest.TestCase):
    """public_keys(sum), counted inside one project at a time."""
    def setUp(self):
        self.net = Network()

    def test_the_worked_sum(self):
        r = self.net.count("right-of-reply", 3)
        self.assertEqual({k: float(v) for k, v in r["weights"].items()}, {"rae": 1.5, "sol": 2, "uma": 1})
        self.assertEqual((float(r["yes"]), float(r["total"]), r["accepted"]), (3.5, 4.5, True))
        self.assertIn("uma", r["dissent"])

    def test_the_counting_rule_is_social_code_too(self):
        self.assertEqual(self.net.policy("right-of-reply", 2)["weight.trusted"], 2)
        rule = self.net.readings["fair-count", 1].rules["count_acceptance"]
        next(t for t in rule.thens if t.target == "weight.trusted").args = (1,)
        r = self.net.count("right-of-reply", 3)
        self.assertEqual((float(r["yes"]), float(r["total"]), r["accepted"]), (2.5, 3.5, False))

    def test_a_change_is_counted_under_the_rules_before_it(self):
        reading = self.net.readings["strangers-first", 3]
        next(t for t in reading.rules["only_me"].thens if t.target == "accept.quorum").args = (99,)
        self.assertTrue(self.net.count("strangers-first", 3)["accepted"])

    def test_a_new_character_has_a_voice_and_no_weight_until_someone_vouches(self):
        info = self.net.info["right-of-reply"]
        info["members"] += [{"name": n, "years": 0, "endorsed_by": [n]} for n in ("alt_one", "alt_two")]
        self.net.characters.update(alt_one={"language": "en"}, alt_two={"language": "en"})
        info["ballots"]["3"] += [["alt_one", "no", "I am new here."], ["alt_two", "no"]]
        r = self.net.count("right-of-reply", 3)
        self.assertEqual((float(r["total"]), r["accepted"]), (4.5, True))
        self.assertEqual(r["dissent"]["alt_one"], "I am new here.")

    def test_silence_stays_in_the_total(self):
        self.net.info["right-of-reply"]["ballots"]["3"].pop()
        r = self.net.count("right-of-reply", 3)
        self.assertEqual((float(r["total"]), r["accepted"]), (4.5, False))

    def test_strangers_and_double_ballots_are_refused(self):
        for who in ("rae", "bao"):
            net = Network()
            net.info["right-of-reply"]["ballots"]["3"].append([who, "yes"])
            with self.subTest(who), self.assertRaises(ValueError):
                net.count("right-of-reply", 3)

    def test_founding_needs_every_founder(self):
        self.net.info["quick-fix"]["ballots"]["1"].pop()
        self.assertFalse(self.net.count("quick-fix", 1)["accepted"])

    def test_a_project_that_could_never_change_is_reported(self):
        self.net.info["quick-fix"]["members"].pop()
        self.net.info["quick-fix"]["ballots"]["1"].pop()
        with patch.object(Network, "until", lambda net, *key: net):
            self.assertTrue(any("too few members" in p for p in self.net.problems()))


class Agents(unittest.TestCase):
    """Agents write the code. People shape what the agents work from."""
    def setUp(self):
        self.net = Network()

    def test_agents_who_read_a_word_differently_stop_the_release(self):
        then = self.net.until("shared-tools", 1)
        entry, steps = then.interact("shared-tools", "the drill breaks")
        self.assertEqual((entry["state"], steps), ("waiting", []))
        self.assertEqual(entry["why"], [{"word": "affected", "readings": {"Kestrel": ("owner",), "Wren": ("owner", "borrower")}}])

    def test_once_people_settle_the_word_both_agents_write_the_same_code(self):
        kestrel, wren = self.net.info["shared-tools"]["agents"]
        self.assertNotEqual(write_code(self.net, "shared-tools", 1, kestrel)[0], write_code(self.net, "shared-tools", 1, wren)[0])
        self.assertEqual(write_code(self.net, "shared-tools", 2, kestrel), write_code(self.net, "shared-tools", 2, wren))

    def test_every_step_names_the_rule_that_asked_for_it(self):
        _, steps = self.net.interact("shared-tools", "the drill breaks")
        self.assertEqual([(s["action"], s["because"]) for s in steps], [
            ("decision.open", ("shared-tools", 3, "fix_or_replace")),
            ("turn.offer", ("right-of-reply", 3, "offer_turn")),
            ("notice.translate", ("right-of-reply", 3, "offer_turn")),
            ("turn.wait", ("shared-tools", 3, "fix_or_replace"))])

    def test_one_axiom_leads_to_different_acts(self):
        tools = [s["action"] for s in self.net.interact("shared-tools", "the drill breaks")[1]]
        ship = [s["action"] for s in self.net.interact("shipping-terms", "a late delivery fee")[1]]
        self.assertIn("turn.offer", tools)
        self.assertEqual(ship, ["notice.send", "turn.wait", "decision.continue"])

    def test_an_axiom_cannot_bring_in_an_act_the_project_never_allowed(self):
        self.net.info["shared-tools"]["allow"].remove("notice.translate")
        entry, steps = self.net.interact("shared-tools", "the drill breaks")
        self.assertEqual(entry["why"], [{"not_allowed": "notice.translate"}])
        self.assertNotIn("notice.translate", [s["action"] for s in steps])

    def test_the_last_release_keeps_running_while_a_new_one_waits(self):
        self.net.info["shared-tools"]["allow"].remove("notice.translate")
        entry, steps = self.net.interact("shared-tools", "the drill breaks")
        self.assertEqual((entry["revision"], entry["state"], entry["running"]), (3, "waiting", 2))
        self.assertIn(("right-of-reply", 2, "offer_turn"), [s["because"] for s in steps])

    def test_a_refused_act_starts_nothing_else(self):
        code, _ = write_code(self.net, "shared-tools", 3, {})
        steps = run(code, ["tool.breaks", "saw"], {"owner": ["odile"], "borrower": []}, ["turn.wait"])
        self.assertEqual([s["action"] for s in steps if s["state"] == "done"], ["turn.wait"])
        self.assertNotIn("turn.offer", [s["action"] for s in steps])

    def test_a_case_written_by_people_can_hold_a_release(self):
        self.net.readings["shared-tools", 3].means["affected"] = ("owner",)
        entry = release(self.net, "shared-tools", 3)
        self.assertEqual((entry["state"], entry["why"][0]["missing"]), ("waiting", ["ines", "tomas"]))

    def test_an_open_word_holds_the_act(self):
        code, opened = write_code(self.net, "right-of-reply", 4, {})
        self.assertEqual(opened, {"affected": ()})
        steps = run(code, ["decision.open", "x"], {}, ["turn.offer", "notice.translate"])
        self.assertTrue(steps and all(s["state"].startswith("held") for s in steps))

    def test_rules_that_answer_each_other_stop(self):
        self.net.readings["quick-fix", 1] = parse(
            "project quick-fix revision 1\nrule ping:\n  when a.a\n  then b.b\nrule pong:\n  when b.b\n  then a.a\n")
        code, _ = write_code(self.net, "quick-fix", 1, {})
        self.assertEqual(len(run(code, ["a.a"], {}, ["a.a", "b.b"])), LIMIT)

    def test_agent_code_is_handed_nothing_but_its_two_tools(self):
        with self.assertRaises(NameError):
            run("def f(event, do, who):\n    open('x')\nRULES = [(f, 'p', 1)]\n", ["a.a"], {}, [])

    def test_the_public_record_is_what_the_agents_would_write_today(self):
        written = {str(p.relative_to(story.PUBLIC).as_posix()): p.read_text(encoding="utf-8")
                   for p in story.PUBLIC.rglob("*") if p.is_file() and "__pycache__" not in p.parts}
        self.assertEqual(written, story.record())


class Meeting(unittest.TestCase):
    def setUp(self):
        self.net = Network()

    def test_a_project_changes_who_discusses_its_own_next_change(self):
        before = self.net.until("right-of-reply", 3).convene("right-of-reply", "x", objector=["ines"])["invited"]
        after = self.net.convene("right-of-reply", "x", objector=["ines"])["invited"]
        self.assertEqual(before, ["rae", "sol", "uma"])
        self.assertEqual(after, ["rae", "sol", "uma", "ines", "bao", "gil"])

    def test_strangers_are_only_asked_if_they_said_yes_to_that(self):
        self.net.characters["gil"].pop("open_to_strangers")
        self.assertNotIn("gil", self.net.convene("right-of-reply", "x", objector=["ines"])["invited"])

    def test_a_refusal_is_never_explained_to_the_others(self):
        met = self.net.convene("right-of-reply", "x", objector=["ines"], declines=["bao"])
        self.assertNotIn("bao", met["coming"])
        self.assertNotIn("bao", met["public_note"])

    def test_without_a_matching_rule_nobody_is_brought_together(self):
        self.assertEqual(self.net.until("right-of-reply", 1).convene("right-of-reply", "x")["invited"], [])

    def test_a_topic_is_an_axiom_read_two_ways(self):
        self.assertIn(("offer_turn", "shared-tools", "shipping-terms"), self.net.topics("odile", "bao"))
        self.assertIn(("offer_turn", "shared-tools", "quick-fix"), self.net.topics("tomas", "gil"))
        self.assertEqual(self.net.topics("mette", "joon"), [])


class OnePerson(unittest.TestCase):
    """Characters, private work, and the machines people build."""
    def setUp(self):
        self.net = Network()
        self.scene = self.net.scenes["the drill breaks"]
        self.offer = {"project": "shared-tools", "to": ["odile", "ines", "tomas"], "topic": "the drill"}

    def fire(self, **scene):
        return self.net.machine("offer-a-repair", self.offer, dict(self.scene, **scene))

    def test_nothing_public_links_two_characters_of_one_person(self):
        people = json.loads((HERE / "people.json").read_text(encoding="utf-8"))["people"]
        said = io.StringIO()
        with contextlib.redirect_stdout(said):
            story.tell()
        public = " ".join([said.getvalue(), json.dumps(self.net.public_view()), *story.record().values()])
        for person in people:
            self.assertNotIn(person, public)
        for file in ("network.py", "agents.py", "story.py", "social_code.py"):
            self.assertNotIn("people.json", (HERE / file).read_text(encoding="utf-8"))

    def test_private_projects_and_early_drafts_stay_out_of_sight(self):
        self.assertNotIn("offer-a-repair", self.net.public_view())
        self.assertNotIn("offer-a-repair", self.net.until("right-of-reply", 3).yet_to_decide("right-of-reply"))
        files = story.record()
        self.assertNotIn("strangers-first/r1.py", files)
        self.assertIn("strangers-first/r3.py", files)
        self.assertNotIn("Offer a Repair", files["README.md"])

    def test_the_machine_saves_one_private_draft(self):
        draft = self.fire()
        self.assertEqual((draft["state"], draft["level"], draft["seen_by"]), ("private draft", .6, ["tomas"]))

    def test_the_signal_fades(self):
        self.assertEqual(self.fire(minutes_late=10), {"state": "quiet", "level": .3})

    def test_it_sleeps_unless_its_owner_armed_exactly_this(self):
        for change in ({"revision": 2}, {"projects": ["quick-fix"]}, {"until": "2026-12-30"}):
            net = Network()
            net.info["offer-a-repair"]["armed"].update(change)
            with self.subTest(change):
                self.assertEqual(net.machine("offer-a-repair", self.offer, self.scene), {"state": "asleep"})
        self.net.info["offer-a-repair"]["armed"] = None
        self.assertEqual(self.fire(), {"state": "asleep"})

    def test_a_high_rate_gives_no_permission(self):
        self.net.info["offer-a-repair"]["observed"] = {"chances": 25, "fired": 25, "this_draft": 25}
        self.net.info["offer-a-repair"]["armed"] = None
        self.assertEqual(self.fire(), {"state": "asleep"})

    def test_three_ways_to_state_a_rate(self):
        self.assertEqual(rates({"chances": 25, "fired": 16, "this_draft": 12}),
                         {"fired": .64, "this_draft": .48, "this_draft_when_fired": .75})
        with self.assertRaises(ValueError):
            rates({"chances": 5, "fired": 6, "this_draft": 0})


if __name__ == "__main__":
    unittest.main()
