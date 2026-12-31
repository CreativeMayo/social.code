import unittest
from decimal import Decimal as D

from encounter import active_release, compose, encounter, load_case, offline, rates, run, tally


class RepairCase(unittest.TestCase):
    def setUp(self):
        self.c = load_case()
        self.a, self.b = self.c["people"]
        self.m = self.c["machine"]

    def match(self):
        return encounter(self.c, self.c["proposed"])["outcome"]

    def test_decision_and_replay(self):
        r = run(self.c)
        self.assertEqual((r["decision"]["yes"], r["decision"]["total"]), (D("3.5"), D("4.5")))
        self.assertEqual(r["active"], "R8")
        self.assertEqual(r["under_previous"]["outcome"], "too far")
        self.assertEqual(r["under_active"]["distance"], D(".13"))
        self.assertEqual(r["under_active"]["topic"], self.c["topic"])

    def test_multiplier_can_flip_decision(self):
        self.c["policy"]["trust_multiplier"] = "1"
        self.assertEqual(run(self.c)["active"], "R7")

    def test_trust_is_distinct_eligible_peers_only(self):
        self.c["members"][1]["endorsed_by"] = ["Rae", "Rae", "Sol", "unknown"]
        self.assertEqual(tally(self.c)["weights"]["Sol"], 1)

    def test_abstention_stays_in_total(self):
        self.c["ballots"].pop()
        decision = tally(self.c)
        self.assertEqual(decision["total"], D("4.5"))
        self.assertFalse(decision["adopted"])

    def test_duplicate_or_unknown_vote_refused(self):
        for who in ("Rae", "nobody"):
            self.c["ballots"].append([who, "yes"])
            with self.assertRaises(ValueError):
                tally(self.c)
            self.c["ballots"].pop()

    def test_acceptance_and_activation_are_separate(self):
        for flag, value in (("dispute_hold", True), ("tests_passed", False)):
            case = load_case()
            case["proposed"][flag] = value
            self.assertTrue(tally(case)["adopted"])
            self.assertEqual(active_release(case, tally(case))["release"], "R7")

    def test_axiom_and_shared_topic_required(self):
        self.b["axioms"] = []
        self.assertEqual(self.match(), "solo only")
        self.b["axioms"] = ["other"]
        self.assertEqual(self.match(), "ineligible")

    def test_proximity_is_inclusive(self):
        self.c["proposed"]["radius"] = ".13"
        self.assertEqual(self.match(), "meeting")
        self.c["proposed"]["radius"] = ".1299"
        self.assertEqual(self.match(), "too far")

    def test_time_is_half_open(self):
        for minute, ok in [(604, False), (605, True), (614, True), (615, False)]:
            self.c["clock_minute"] = minute
            self.assertEqual(self.match() == "meeting", ok)

    def test_no_default_for_missing_dimension(self):
        del self.a["values"]["urgency"]
        self.assertEqual(self.match(), "missing dimension")

    def test_block_withdrawal_decline_and_scope(self):
        for field, value in (("blocked", True), ("projection", False),
                             ("accept", False), ("group", "other")):
            case = load_case()
            case["people"][1][field] = value
            trace = run(case)
            self.assertNotIn("topic", trace["under_active"])
            self.assertNotIn("rehearsal", trace)

    def test_signal_and_reuse(self):
        event = self.c["event"]
        self.assertEqual(compose(self.m, event, 610)["level"], .6)
        self.assertIsNone(compose(self.m, event, 620))
        self.m["aim"] = "self"
        self.assertIn("Friday", compose(self.m, event, 610)["draft"])
        self.assertIsNone(compose(self.m, dict(event, kind="praise"), 610))

    def test_offline_delivery_is_private_and_idempotent(self):
        log = {}
        first = offline(self.c, 610, log)
        self.assertEqual(first["outcome"], "private draft")
        self.assertEqual(offline(self.c, 630, log), first)
        self.assertEqual(len(log), 1)

    def test_grant_checked_at_both_ends(self):
        log = {}
        def revoke():
            self.c["grant"]["revoked"] = True
        self.assertEqual(offline(self.c, 610, log, revoke)["outcome"], "not authorised")
        self.assertEqual(log, {})

    def test_no_offline_privilege_expansion(self):
        for key, value in (("owner", "Bea"), ("group", "other"), ("release", "R7"),
                           ("machine", "changed"), ("effect", "send"), ("end", 610),
                           ("start", 611), ("kind", "other"), ("revoked", True)):
            self.c["grant"] = dict(load_case()["grant"], **{key: value})
            self.assertEqual(offline(self.c, 610, {})["outcome"], "not authorised")

    def test_prediction_cannot_grant_permission(self):
        self.c["manual_history"] = {"opportunities": 25, "firings": 25, "narrative_ii": 25}
        self.c["grant"]["revoked"] = True
        self.assertEqual(run(self.c)["offline_replay"]["outcome"], "not authorised")

    def test_three_denominators(self):
        self.assertEqual(rates(self.c["manual_history"]),
                         {"fired": .64, "ii": .48, "ii_given_fired": .75})
        self.assertIsNone(rates(dict(opportunities=0, firings=0, narrative_ii=0))["fired"])


if __name__ == "__main__":
    unittest.main()
