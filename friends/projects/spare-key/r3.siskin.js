rules["who_has_it"] = function (event, facts, act, who) {
  act("note.keep", who("owner"), event[1], event[2]);
  act("date.ask", who("borrower"), event[1], event[2]);
};

rules["both_know_the_date"] = function (event, facts, act, who) {
  act("note.keep", who("borrower"), event[1], event[2]);
};

rules["back_again"] = function (event, facts, act, who) {
  if (facts("owner_has_it") !== true) return;
  act("note.close", who("owner"), event[1]);
  act("note.close", who("borrower"), event[1]);
  act("reminder.stop", who("borrower"), event[1]);
};

rules["one_nudge"] = function (event, facts, act, who) {
  if (!(facts("days_late") > 0)) return;
  if (facts("borrower_reminders") > 0) return;
  act("reminder.send", who("borrower"), event[1]);
};

rules["go_and_get_it"] = function (event, facts, act, who) {
  if (!(facts("days_late") > 0)) return;
  if (!(facts("borrower_reminders") >= 1)) return;
  if (!(facts("days_since_nudge") >= 2)) return;
  if (facts("owner_reminders") > 0) return;
  act("reminder.send", who("owner"), event[1]);
};

rules["say_so_and_we_mend_it"] = function (event, facts, act, who) {
  act("mend.invite", who("owner"), event[1]);
  act("mend.invite", who("borrower"), event[1]);
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", "I've lent something", "tool.lent");
  act("screen.button", "Yes to that date", "date.agreed");
  act("screen.button", "It's back", "tool.returned");
  act("screen.button", "It's late", "tool.late");
  act("screen.button", "It's broken", "tool.broken");
  act("screen.say", "If you broke it, say so and we'll mend it.");
};

rules["let_them_go"] = function (event, facts, act, who) {
  act("access.end", who("leaver"));
  act("data.handover", who("leaver"));
  act("reminder.stop", who("leaver"));
};

rules["give_it_back"] = function (event, facts, act, who) {
  if (!(facts("things_borrowed") > 0)) return;
  act("return.ask", who("leaver"));
};

rules["say_before_joining"] = function (event, facts, act, who) {
  act("warning.show", who("arriver"));
};
