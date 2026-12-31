rules["out_is_out"] = function (event, facts, act, who) {
  act("plan.out", who("company"));
  act("reminder.stop", who("dropper"));
};

rules["morning_after"] = function (event, facts, act, who) {
  act("no.forget", who("company"));
  act("no.forget", who("dropper"));
};

rules["pot_needs_someone"] = function (event, facts, act, who) {
  if (facts("was_cooking") !== true) return;
  act("pot.offer", who("company"));
};

rules["nobody_took_the_pot"] = function (event, facts, act, who) {
  act("evening.off", who("company"));
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", "I'm out tonight", "evening.dropped");
  act("screen.say", "One press. Nobody will ask you why. Coming with a child is just coming.");
};

rules["let_them_go"] = function (event, facts, act, who) {
  act("access.end", who("leaver"));
  act("data.handover", who("leaver"));
  act("reminder.stop", who("leaver"));
};

rules["give_it_back"] = function (event, facts, act, who) {
  if (!(facts("things_borrowed") >= 1)) return;
  act("return.ask", who("leaver"));
};

rules["say_before_joining"] = function (event, facts, act, who) {
  act("warning.show", who("arriver"));
};
