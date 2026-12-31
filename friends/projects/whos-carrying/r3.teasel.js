rules["go_round"] = function (event, facts, act, who) {
  act("turn.offer", who("asked"), event[1]);
};

rules["not_me_this_time"] = function (event, facts, act, who) {
  if (!(facts("people_left") >= 1)) return;
  act("note.send", who("asker"), "Not me this time.");
  act("turn.offer", who("next"), event[1]);
};

rules["let_my_machine_say_it"] = function (event, facts, act, who) {
  if (facts("lets_it_answer") !== true) return;
  if (!(facts("jobs_done") >= facts("plenty"))) return;
  act("turn.passed", event[1]);
};

rules["nobody_this_time"] = function (event, facts, act, who) {
  if (!(facts("people_left") < 1)) return;
  act("note.send", who("asker"), "Nobody this time. Make it smaller or let it go.");
};

rules["it_counts"] = function (event, facts, act, who) {
  act("note.keep", who("doer"), event[1]);
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", "Something needs doing", "turn.needed");
  act("screen.button", "Not me this time", "turn.passed");
  act("screen.button", "I did a job, even a dull one", "work.done");
  act("screen.say", "Chasing people and explaining things is work too. Your count is yours, nobody else sees it.");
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
