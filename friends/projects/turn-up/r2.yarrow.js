rules["say_you_are_in"] = function (event, facts, act, who) {
  act("plan.in", who("company"));
};

rules["shove"] = function (event, facts, act, who) {
  if (facts("shoves_on") !== true) return;
  if (facts("is_out") === true) return;
  if (!(facts("shoves_had") < 2)) return;
  act("shove.send", who("goer"), `You said you'd be here. Shoes on, I'll see you there.`);
};

rules["name_someone"] = function (event, facts, act, who) {
  act("person.ask", who("arriver"));
};

rules["porch_light"] = function (event, facts, act, who) {
  if (facts("named_someone") !== true) return;
  if (facts("has_left") === true) return;
  if (!(facts("days_quiet") >= facts("days_chosen"))) return;
  if (facts("already_told") === true) return;
  act("knock.ask", who("named"));
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", `I'm in`, `going.said`);
  act("screen.button", `Stop my clock for two weeks`, `clock.stopped`);
  act("screen.say", `Two shoves at most, then it's quiet. None at all unless you switched them on.`);
};

rules["stop_my_clock"] = function (event, facts, act, who) {
  act("clock.hold", who("stopper"), 14);
};

rules["evening_kit"] = function (event, facts, act, who) {
  act("kit.say", who("goer"), `Bag by the door the night before.`);
};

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
